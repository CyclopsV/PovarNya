package database

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New создает пул подключений с БД и проверяет соединения
//
// Принимает:
//   - ctx = Контекст выполнения
//   - dsn = Адрес для подключения к базе данных
//
// Возвращает:
//   - Пул подключений к базе данных
//   - Ошибку создания пула
func New(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	slog.Info("Создание пула подключений к базе данных")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	slog.Info("Пул подключений к базе данных создан")
	return pool, nil
}
