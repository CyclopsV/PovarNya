package recipe

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"gitverse.ru/Cyclops/PovarNya/internal/respond"
)

type Handler struct {
	service *Service
	repo    Repository
}

// NewHandler создает хендлер и привязывает сервис и репозиторий к нему
func NewHandler(r Repository, s *Service) *Handler {
	return &Handler{
		service: s,
		repo:    r,
	}
}

// Create создает рецепт. Возвращает клиенту ID
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respond.Error(w, http.StatusBadRequest, "Не корректный JSON запроса")
		slog.Warn("Не удалось распарсить JSON при создании рецепта", "error", err)
		return
	}

	id, err := h.service.Create(r.Context(), in)
	switch {
	case errors.Is(err, ErrEmptyIngredients):
		respond.Error(w, http.StatusBadRequest, "Не указаны ингредиенты для рецепта. Должен быть минимум 1 ингредиент")
		slog.Warn("Попытка создания рецепта без ингредиентов", "name", in.Name, "error", err)
		return
	case errors.Is(err, ErrAlreadyExists):
		respond.Error(w, http.StatusConflict, "Рецепт с таким названием уже существует")
		slog.Warn("Попытка создания дубликата рецепта", "name", in.Name, "error", err)
		return
	case errors.Is(err, ErrProductNotFound):
		respond.Error(w, http.StatusBadRequest, "В ингредиентах указан продукт, которого нет в базе")
		slog.Warn("Попытка создания рецепта с несуществующим продуктом", "name", in.Name, "error", err)
		return
	case errors.Is(err, ErrDuplicateIngredient):
		respond.Error(w, http.StatusBadRequest, "Данный ингредиент уже есть в этом рецепте")
		slog.Warn("Попытка повторного добавления ингредиента в рецепт", "name", in.Name, "error", err)
		return
	case errors.Is(err, ErrInvalidCount):
		respond.Error(w, http.StatusBadRequest, "Указано количество ингредиента равное 0 или меньше")
		slog.Warn("Попытка добавить ингредиент с нулевым или отрицательным количеством", "name", in.Name, "error", err)
		return
	case err != nil:
		respond.Error(w, http.StatusInternalServerError, "Не удалось создать рецепт. Ошибка сервера")
		slog.Error("Не удалось создать рецепт", "name", in.Name, "error", err)
		return
	}

	if err := respond.JSON(w, http.StatusCreated, map[string]int64{"id": id}); err != nil {
		slog.Error("Ошибка отправки ID созданного рецепта", "ID", id, "error", err)
	}
}

// GetByID возвращает полный рецепт по его ID
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "Указан некорректный ID рецепта")
		slog.Warn("Ошибка при получении ID рецепта", "ID", r.PathValue("id"), "error", err)
		return
	}
	// ID в базе начинается с 1
	if id < 1 {
		respond.Error(w, http.StatusBadRequest, "ID рецепта не может быть меньше 1")
		slog.Warn("Запрошен рецепт с некорректным ID", "ID", r.PathValue("id"))
		return
	}

	recipe, err := h.repo.GetByID(r.Context(), id)
	switch {
	case errors.Is(err, ErrRecipeNotFound):
		respond.Error(w, http.StatusNotFound, "Рецепт с указанным ID не найден")
		slog.Warn("Рецепт с указанным ID не найден", "ID", id)
		return
	case err != nil:
		respond.Error(w, http.StatusInternalServerError, "Не удалось получить рецепт. Ошибка сервера")
		slog.Error("Не удалось получить рецепт", "ID", id, "error", err)
		return
	}

	if err := respond.JSON(w, http.StatusOK, recipe); err != nil {
		slog.Error("Ошибка отправки рецепта", "ID", id, "error", err)
	}
}
