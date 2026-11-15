package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Server struct {
	srv *http.Server
}

// Настройка и сборка сервера
func NewServer(addr string, port int, h http.Handler) *Server {
	slog.Debug("Создание сервера")

	srv := http.Server{
		Addr:         fmt.Sprintf("%v:%v", addr, port),
		Handler:      h,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	slog.Debug("Сервер создан")
	return &Server{srv: &srv}
}

// Запуск сервера
func (srv *Server) Run() error {
	client := fmt.Sprintf("http://%v/", srv.srv.Addr)
	api := fmt.Sprintf("http://%v/api/", srv.srv.Addr)
	slog.Info("Сервер запущен", "client", client, "api", api)
	err := srv.srv.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}
