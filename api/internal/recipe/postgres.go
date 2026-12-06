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
