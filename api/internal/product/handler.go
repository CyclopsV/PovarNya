package product

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"gitverse.ru/Cyclops/PovarNya/internal/respond"
	"gitverse.ru/Cyclops/PovarNya/internal/unit"
)

type Handler struct {
	repo    Repository
	service *Service
}

// NewHandler создает хендлер и привязывает репозиторий к нему
func NewHandler(repo Repository, service *Service) *Handler {
	return &Handler{
		repo:    repo,
		service: service,
	}
}

// List возвращает клиенту JSON со списком всех продуктов
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.List(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "Ошибка получения списка продуктов")
		slog.Error("Ошибка получения списка продуктов", "error", err)
		return
	}

	if err := respond.JSON(w, http.StatusOK, products); err != nil {
		slog.Error("Ошибка отправки списка продуктов", "error", err)
	}
}

// Create создает продукт. Возвращает клиенту ID
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respond.Error(w, http.StatusBadRequest, "Не корректный JSON запроса")
		slog.Warn("Не удалось распарсить JSON при создании продукта", "error", err)
		return
	}

	id, err := h.service.Create(r.Context(), in)

	switch {
	case errors.Is(err, ErrWeightOnlyForPiece):
		respond.Error(w, http.StatusBadRequest, "Вес указывается только для штучного продукта")
		slog.Warn("Попытка создания не штучного продукта с указанием веса", "data", in, "error", err)
		return
	case errors.Is(err, ErrWeightRequired):
		respond.Error(w, http.StatusBadRequest, "Для штучного продукта вес обязателен")
		slog.Warn("Попытка создания штучного продукта без веса", "data", in, "error", err)
		return
	case errors.Is(err, ErrAlreadyExists):
		respond.Error(w, http.StatusConflict, "Продукт уже существует. Создание дубликатов запрещено")
		slog.Warn("Попытка создания дубликата продукта", "data", in, "error", err)
		return
	case errors.Is(err, unit.ErrNotFound):
		respond.Error(w, http.StatusBadRequest, "Указана некорректная единица измерений")
		slog.Warn("Попытка создания продукта с некорректной единицей измерений", "data", in, "error", err)
		return
	case err != nil:
		respond.Error(w, http.StatusInternalServerError, "Не удалось создать продукт. Ошибка сервера")
		slog.Error("Не удалось создать продукт", "data", in, "error", err)
		return
	}

	if err := respond.JSON(w, http.StatusCreated, map[string]int64{"id": id}); err != nil {
		slog.Error("Ошибка отправки ID созданного продукта", "ID", id, "error", err)
	}
}
