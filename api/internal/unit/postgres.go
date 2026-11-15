package unit

import (
	"context"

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
