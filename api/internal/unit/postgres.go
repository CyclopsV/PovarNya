package unit

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Резалицаия интерфейса Repository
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
func (pr *PostgresRepository) List(ctx context.Context) ([]Unit, error) {
	sql := "SELECT id, name, alias FROM units ORDER BY id"
	rows, err := pr.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	units := make([]Unit, 0)
	for rows.Next() {
		unit := Unit{}
		if err := rows.Scan(&unit.ID, &unit.Name, &unit.Alias); err != nil {
			return nil, err
		}
		units = append(units, unit)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return units, nil
}

// GetByID - Реализует Repository.GetByID()
func (pr *PostgresRepository) GetByID(ctx context.Context, id int64) (Unit, error) {
	sql := "SELECT id, name, alias FROM units WHERE id=$1"
	u := Unit{}
	err := pr.pool.QueryRow(ctx, sql, id).Scan(&u.ID, &u.Name, &u.Alias)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Unit{}, ErrNotFound
		}
		return Unit{}, err
	}

	return u, nil
}
