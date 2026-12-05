package recipe

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"gitverse.ru/Cyclops/PovarNya/internal/product"
)

// Recipe - Рецепт
//
//	ID = ID рецепта
//	Name = Название (Обязательно)
//	Description = Описание
//	Instructions = Инструкции по приготовлению
//	CookingTime = Время приготовления в минутах
//	Ingredients = Список продуктов используемых в рецепте
//	CreatedAt = Дата добавления
//	UpdatedAt = Дата обновления (может не быть)
type Recipe struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	Description  *string         `json:"description"`
	Instructions json.RawMessage `json:"instructions"`
	CookingTime  *int            `json:"cooking_time"`
	Ingredients  []Ingredient    `json:"ingredients"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    *time.Time      `json:"updated_at"`
}

// Ingredient - Продукт в рецепте и его вес
type Ingredient struct {
	Product product.Product `json:"product"`
	Count   float64         `json:"count"`
}

// CreateInput - Вход для создания рецепта
//
//	Name = Название (Обязательно)
//	Description = Описание (Не обязательно)
//	Instructions = Инструкции по приготовлению (Не обязательно)
//	CookingTime = Время приготовления в минутах. (Не обязательно)
//	Ingredients = Список продуктов и их количества (обязательно, не менее одного)
type CreateInput struct {
	Name         string                  `json:"name"`
	Description  *string                 `json:"description"`
	Instructions json.RawMessage         `json:"instructions"`
	CookingTime  *int                    `json:"cooking_time"`
	Ingredients  []CreateInputIngredient `json:"ingredients"`
}

// CreateInputIngredient - Вход для создания ингредиента
//
// Count обязателен и должен быть >0
type CreateInputIngredient struct {
	ProductID int64   `json:"product_id"`
	Count     float64 `json:"count"`
}

type Repository interface {

	// CreateRecipe создает рецепт
	//
	// Создает рецепт без ингредиентов. После создания рецепта требуется добавить ингредиент(ы) с помощью CreateIngredients()
	// Возвращает ID созданного рецепта
	CreateRecipe(ctx context.Context, tx pgx.Tx, in CreateInput) (int64, error)

	// CreateIngredients добавляет ингредиенты в рецепт
	CreateIngredients(ctx context.Context, tx pgx.Tx, recipeID int64, ings []CreateInputIngredient) error
}
