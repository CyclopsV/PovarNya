package product

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository- Резалицаия интерфейса Repository
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository - Создает реализацию интерфейса Repository для Postgres
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool: pool,
	}
}

// List - Реализует Repository.List()
func (pr *PostgresRepository) List(ctx context.Context) ([]Product, error) {
	sql := "SELECT id, name, calories, barcode, unit_id, unit_weight, created_at, updated_at FROM products ORDER BY id"
	rows, err := pr.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		product := Product{}
		if err := rows.Scan(&product.ID, &product.Name, &product.Calories, &product.Barcode, &product.UnitID,
			&product.UnitWeight, &product.CreatedAt, &product.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// Create - Реализует Repository.Create()
func (pr *PostgresRepository) Create(ctx context.Context, in CreateInput) (int64, error) {
	sql := "INSERT INTO products (name, calories, barcode, unit_id,	unit_weight) VALUES ($1, $2, $3, $4, $5 ) RETURNING id"

	id := int64(0)
	err := pr.pool.QueryRow(ctx, sql, in.Name, in.Calories, in.Barcode, in.UnitID, in.UnitWeight).Scan(&id)

	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return 0, ErrAlreadyExists
	case err != nil:
		return 0, err
	}

	return id, nil
}
