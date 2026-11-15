package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config структура для хранения настроек приложения
//
// Поля:
//   - ServerAddr = Хост сервера
//   - ServerPort = Порт сервера
//   - DBURL = DSN для подключения к базе данных
type Config struct {
	ServerAddr string
	ServerPort int
	DBURL      string
}

// Load загружает настройки указанные в переменных среды или в файле .env
//
// Значения по умолчанию:
//   - cfg.ServerAddr = localhost
//   - cfg.ServerPort = 8080
//   - cfg.DBURL = Не предусмотренно (ошибка)
//
// Возвращает:
//   - Собранные настройки
//   - Ошибку сборки
func Load() (*Config, error) {
	var err error
	slog.Info("Загрузка настроек")

	if err = godotenv.Load(".env"); err != nil {
		slog.Warn("Ошибка загрузки файла настроек (.env)", "error", err)
	}

	cfg := Config{}

	cfg.ServerAddr = os.Getenv("SERVER_ADDR")
	if cfg.ServerAddr == "" {
		cfg.ServerAddr = "localhost"
		slog.Warn("Не указан хост. Установлен хост по умолчанию.", "server_host", cfg.ServerAddr)
	}

	cfg.ServerPort, err = strconv.Atoi(os.Getenv("SERVER_PORT"))
	if err != nil {
		cfg.ServerPort = 8080
		slog.Warn("Не указан порт или ошибка парсинга. Установлен порт по умолчанию.", "server_port", cfg.ServerPort, "error", err)
	}

	cfg.DBURL = os.Getenv("DATABASE_URL")
	if cfg.DBURL == "" {
		return nil, errors.New("Не указан адрес базы данных")
	}

	slog.Info("Настройки загружены")
	return &cfg, nil
}
