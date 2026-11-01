package main

import (
	"log/slog"
	"os"

	"gitverse.ru/Cyclops/PovarNya/internal/server"
)

func main() {
	// Настрока логера
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	// Создание сервера
	server := server.NewServer("", "8080")

	// Запуск сервера
	server.Run()
}
