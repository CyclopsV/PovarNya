package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitverse.ru/Cyclops/PovarNya/internal/database"
	"gitverse.ru/Cyclops/PovarNya/internal/product"
	"gitverse.ru/Cyclops/PovarNya/internal/recipe"
	"gitverse.ru/Cyclops/PovarNya/internal/respond"
	"gitverse.ru/Cyclops/PovarNya/internal/unit"
)

// NewHandler сборка хендлеров для сервера
func NewHandler(pool *pgxpool.Pool) http.Handler {
	unitRepo := unit.NewPostgresRepository(pool)
	productRepo := product.NewPostgresRepository(pool)
	recipeRepo := recipe.NewPostgresRepository(pool)

	tm := database.NewPGXTransactionManager(pool)

	productService := product.NewService(productRepo, unitRepo)
	recipeService := recipe.NewService(recipeRepo, tm)

	unitHendler := unit.NewHandler(unitRepo)
	productHandler := product.NewHandler(productRepo, productService)
	recipeHandler := recipe.NewHandler(recipeRepo, recipeService)
	apiRouter := newAPIRouter(unitHendler, productHandler, recipeHandler)

	handler := http.NewServeMux()
	handler.Handle("/api/", http.StripPrefix("/api", apiRouter))
	handler.Handle("/", newClientRouter())

	return handler
}

// newAPIRouter собирает API роутера (префикс `/api`)
func newAPIRouter(u *unit.Handler, p *product.Handler, r *recipe.Handler) http.Handler {
	slog.Debug("Сборка роутера API")
	api := http.NewServeMux()

	api.HandleFunc("GET /health", healthHandler)
	api.HandleFunc("GET /units", u.List)
	api.HandleFunc("GET /products", p.List)
	api.HandleFunc("POST /products", p.Create)
	api.HandleFunc("POST /recipes", r.Create)
	api.HandleFunc("GET /recipes/{id}", r.GetByID)

	slog.Info("Собран роутер Сборка роутера API")
	return api
}

// newClientRouter собирает клиентский роутер
func newClientRouter() http.Handler {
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
