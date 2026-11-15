package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitverse.ru/Cyclops/PovarNya/internal/respond"
	"gitverse.ru/Cyclops/PovarNya/internal/unit"
)

// NewHandler сборка хендлеров для сервера
func NewHandler(pool *pgxpool.Pool) http.Handler {
	unitHendler := unit.NewHandler(unit.NewPostgresRepository(pool))
	apiRout := apiRouter(unitHendler)

	handler := http.NewServeMux()
	handler.Handle("/api/", http.StripPrefix("/api", apiRout))
	handler.Handle("/", clientRouter())

	return handler
}

// apiRouter собирает API роутера (префикс `/api`)
func apiRouter(units *unit.Handler) http.Handler {
	slog.Debug("Сборка роутера API")
	api := http.NewServeMux()

	api.HandleFunc("GET /health", healthHandler)
	api.HandleFunc("GET /units", units.List)

	slog.Info("Собран роутер Сборка роутера API")
	return api
}

// clientRouter собирает клиентский роутер
func clientRouter() http.Handler {
	slog.Debug("Сборка роутера клиента")
	clt := http.NewServeMux()

	clt.HandleFunc("GET /", indexHandler)

	slog.Info("Собран роутер клиента")
	return clt
}

// healthHandler ендпоинт для проверки статуса сервера
func healthHandler(w http.ResponseWriter, r *http.Request) {
	type HealthResponse struct {
		Status    string `json:"status"`
		Timestamp string `json:"timestamp"`
		Version   string `json:"version,omitempty"`
	}

	resp := HealthResponse{
		Status:    "OK",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "0",
	}

	if err := respond.JSON(w, http.StatusOK, resp); err != nil {
		slog.Error("Не обработан запрос здоровья", "error", err)
		return
	}
}

// Главная страница
func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("index"))
}
