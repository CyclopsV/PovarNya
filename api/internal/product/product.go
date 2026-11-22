package product

import (
	"context"
	"errors"
	"time"
)

// Product - Продукт
//
//	ID = ID продукта
//	Name = Название
//	Calories = Энергетическая ценность (может не быть)
//	Barcode = Штрих-код продукта (может не быть)
//	UnitID = ID единиц измерений
//	UnitWeight = Вес штуки (используется только для продуктов в штуках)
//	CreatedAt = Дата добавления
//	UpdatedAt = Дата обновления (может не быть)
type Product struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Calories   *float64   `json:"calories"`
	Barcode    *string    `json:"barcode"`
	UnitID     int64      `json:"unit_id"`
	UnitWeight *float64   `json:"unit_weight"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

// CreateInput - Вход для создания продукта
//
//	Name = Название (обязательно)
//	Calories = Энергетическая ценность (может не быть)
//	Barcode = Штрих-код продукта (может не быть)
//	UnitID = ID единиц измерений (обязательно)
//	UnitWeight = Вес штуки (используется только для продуктов в штуках)
type CreateInput struct {
	Name       string   `json:"name"`
	Calories   *float64 `json:"calories"`
	Barcode    *string  `json:"barcode"`
	UnitID     int64    `json:"unit_id"`
	UnitWeight *float64 `json:"unit_weight"`
}

type Repository interface {

	// List возвращает все продукты по возрастанию ID.
	//
	// Если таблица пустая, вернет пустой срез
	List(ctx context.Context) ([]Product, error)

	// Create создает продукт.
	//
	// Принимает: Заполненную структуру CreateInput
	//
	// Возвращает: ID созданного продукта
	Create(ctx context.Context, productIn CreateInput) (int64, error)
}

var (
	// У штуки нет веса
	ErrWeightRequired = errors.New("для штучных нужен вес")

	// У не штуки указан вес
	ErrWeightOnlyForPiece = errors.New("вес только для штучных")

	// Попытка создать дубликат
	ErrAlreadyExists = errors.New("продукт с таким названием уже существует")
)
