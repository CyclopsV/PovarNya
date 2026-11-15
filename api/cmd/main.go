package main

import (
	"context"
	"log/slog"
	"os"

	"gitverse.ru/Cyclops/PovarNya/internal/app"
	"gitverse.ru/Cyclops/PovarNya/internal/config"
	"gitverse.ru/Cyclops/PovarNya/internal/database"
	"gitverse.ru/Cyclops/PovarNya/internal/server"
	"gitverse.ru/Cyclops/PovarNya/migrations"
)

func main() {
	// Настрока логера
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	// Загрузка настроек
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Ошибка сборки настроек приложения", "error", err)
		os.Exit(1)
	}

	// Создание пула подключений к базе данных
	pool, err := database.New(context.Background(), cfg.DBURL)
	if err != nil {
		slog.Error("Ошибка создания пула подключений к базе данных", "error", err)
		os.Exit(1)
	}

	// Установка миграций
	if err := migrations.Up(pool); err != nil {
		slog.Error("Ошибка установки миграций", "error", err)
		pool.Close()
		os.Exit(1)
	}

	// Отложенное закрытие пула подключений к базе данных
	defer pool.Close()

	// Создание сервера
	srv := server.NewServer(cfg.ServerAddr, cfg.ServerPort, app.NewHandler(pool))

	// Запуск сервера
	if err := srv.Run(); err != nil {
		slog.Error("Ошибка запуска сервера", "error", err)
		os.Exit(1)
	}
}
