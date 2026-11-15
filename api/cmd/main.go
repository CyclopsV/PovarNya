package main

import (
	"context"
	"log/slog"
	"os"

	"gitverse.ru/Cyclops/PovarNya/internal/config"
	"gitverse.ru/Cyclops/PovarNya/internal/database"
	"gitverse.ru/Cyclops/PovarNya/internal/server"
)

func main() {
	// Настрока логера
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Ошибка сборки настроек приложения", "error", err)
		os.Exit(1)
	}

	pool, err := database.New(context.Background(), cfg.DBURL)
	if err != nil {
		slog.Error("Ошибка создания пула подключений к базе данных", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Создание сервера
	server := server.NewServer(cfg.ServerAddr, cfg.ServerPort)

	// Запуск сервера
	server.Run()
}
