package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Server struct {
	srv *http.Server
}

// Настройка и сборка сервера
func NewServer(addr string, port int) Server {
	slog.Debug("Создание сервера")
	handler := http.NewServeMux()
	handler.Handle("/api/", http.StripPrefix("/api", apiRouter()))
	handler.Handle("/", clientRouter())

	srv := http.Server{
		Addr:         fmt.Sprintf("%v:%v", addr, port),
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	slog.Debug("Сервер создан")
	return Server{srv: &srv}
}

// Запуск сервера
func (srv *Server) Run() error {
	slog.Debug("Сервер запущен: http://localhost:8080/ (http://localhost:8080/api/)")
	err := srv.srv.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}

// Сборка API роутера (префикс `/api`)
func apiRouter() http.Handler {
	slog.Debug("Сборка роутера API")
	api := http.NewServeMux()

	api.HandleFunc("GET /halth", healthHandler)

	slog.Debug("Собран роутер Сборка роутера API")
	return api
}

// Сборка клиентского роутера
func clientRouter() http.Handler {
	slog.Debug("Сборка роутера клиента")
	clt := http.NewServeMux()

	clt.HandleFunc("GET /", indexHandler)

	slog.Debug("Собран роутер клиента")
	return clt
}

// Статус сервера
func healthHandler(w http.ResponseWriter, r *http.Request) {
	type HealthResponse struct {
		Status    string `json:"status"`
		Timestamp string `json:"timestamp"`
		Version   string `json:"version,omitempty"`
	}

	w.Header().Set("Content-Type", "application/json")
	resp := HealthResponse{
		Status:    "OK",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "0",
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// Главная страница
func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("index"))
}
