package unit

import (
	"log/slog"
	"net/http"

	"gitverse.ru/Cyclops/PovarNya/internal/respond"
)

type Handler struct {
	repo Repository
}

// NewHandler создает хендлер и привязывает репозиторий к нему
func NewHandler(repo Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

// List возвращает клиенту JSON со списком всех единиц измерений
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	units, err := h.repo.List(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "Ошибка получения списка единиц измерений")
		slog.Error("Ошибка получения списка единиц измерений", "error", err)
		return
	}

	if err := respond.JSON(w, http.StatusOK, units); err != nil {
		slog.Error("Ошибка отправки списка единиц измерений", "error", err)
	}
}
