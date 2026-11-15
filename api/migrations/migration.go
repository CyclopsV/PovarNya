package migrations

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Up устанавливает миграции
//
// Принимает:
//   - pool = Пул подключений к базе данных
//
// Возвращает
//   - Ошибку, если миграции не удалось накатить
func Up(pool *pgxpool.Pool) error {
	slog.Info("Накатка миграций базы данных")
	db := stdlib.OpenDBFromPool(pool)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	goose.SetBaseFS(FS)
	if err := goose.Up(db, "."); err != nil {
		return err
	}
	slog.Info("Миграции накачены")
	return nil
}
