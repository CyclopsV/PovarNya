package recipe

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository- Реализация интерфейса Repository
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository - Создает реализацию интерфейса Repository для Postgres
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool: pool,
	}
}

// CreateRecipe - Реализует Repository.CreateRecipe()
func (pr *PostgresRepository) CreateRecipe(ctx context.Context, tx pgx.Tx, in CreateInput) (int64, error) {
	sql := "INSERT INTO recipes (name, description, instructions, cooking_time) VALUES ($1, $2, $3, $4) RETURNING id"

	id := int64(0)
	err := tx.QueryRow(ctx, sql, in.Name, in.Description, in.Instructions, in.CookingTime).Scan(&id)

	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return 0, ErrAlreadyExists
	case err != nil:
		return 0, err
	}

	return id, nil
}

// CreateIngredients - Реализует Repository.CreateIngredients()
func (pr *PostgresRepository) CreateIngredients(ctx context.Context, tx pgx.Tx, recipeID int64, ings []CreateInputIngredient) error {
	groups := make([]string, 0, len(ings))
	args := make([]any, 0, len(ings)*3)
	for i, v := range ings {
		k := i*3 + 1
		groups = append(groups, fmt.Sprintf("($%d, $%d, $%d)", k, k+1, k+2))
		args = append(args, recipeID, v.ProductID, v.Count)
	}

	sql := "INSERT INTO recipes_products (recipe_id, product_id, count) VALUES " + strings.Join(groups, ",")

	_, err := tx.Exec(ctx, sql, args...)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return ErrProductNotFound
		case "23514":
			return ErrInvalidCount
		case "23505":
			return ErrDuplicateIngredient
		}
	}
	return err
}

// GetByID - Реализует Repository.GetByID()
func (pr *PostgresRepository) GetByID(ctx context.Context, id int64) (Recipe, error) {
	// Обращение к базе разделено (не использовался JOIN), чтобы не мапить повторно структуру рецепта несколько раз и сразу определить
	// есть ли сам рецепт.
	// Вызываются без транзакции - могут видеть разное состояние базы. На данный момент не реализовано изменение рецептов, разные снимки
	// базы допустимы.
	sqlRecipe := "SELECT id, name, description, instructions, cooking_time, created_at, updated_at FROM recipes WHERE id = $1"
	var r Recipe
	err := pr.pool.QueryRow(ctx, sqlRecipe, id).Scan(&r.ID, &r.Name, &r.Description, &r.Instructions, &r.CookingTime, &r.CreatedAt, &r.UpdatedAt)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// Ошибка если рецепт не найден в базе. Ошибка pgx.ErrNoRows есть только у pool.QueryRow()
		return Recipe{}, ErrRecipeNotFound
	case err != nil:
		return Recipe{}, err
	}

	// make до цикла: при пустом составе Next() сразу false - срез остался бы nil, а контракт обещает []
	r.Ingredients = make([]Ingredient, 0)
	// Выборка ингредиентов отдельно - более очевидно, что ингредиентов нет. Также нет дублирования строк с данными самого рецепта.
	sqlIngredients := `SELECT p.id, p.name, p.calories, p.barcode, p.unit_id, p.unit_weight, p.created_at, p.updated_at, rp.count 
					FROM recipes_products rp 
					JOIN products p ON rp.product_id = p.id 
					WHERE rp.recipe_id = $1`
	rows, err := pr.pool.Query(ctx, sqlIngredients, id)
	if err != nil {
		return Recipe{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var i Ingredient
		if err := rows.Scan(&i.Product.ID, &i.Product.Name, &i.Product.Calories, &i.Product.Barcode, &i.Product.UnitID, &i.Product.UnitWeight,
			&i.Product.CreatedAt, &i.Product.UpdatedAt, &i.Count); err != nil {
			return Recipe{}, err
		}
		r.Ingredients = append(r.Ingredients, i)
	}

	// Проверка ошибки при сканировании строк. rows.Next() может получить false из-за ошибки базы, эта ошибка не будет поймана внутри
	// цикла, так как цикл не выполнится
	if err := rows.Err(); err != nil {
		return Recipe{}, err
	}

	return r, nil
}
