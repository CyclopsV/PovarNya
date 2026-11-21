package unit

import (
	"context"
	"errors"
)

// Unit - Единица измерений
//
//	ID = ID единицы измерения
//	Name = Полное название
//	Alias = Сокращенное название (может не быть)
type Unit struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Alias *string `json:"alias"`
}

type Repository interface {

	// List возвращает все единицы по возрастанию ID.
	//
	// Если таблица пустая, вернет пустой срез
	List(ctx context.Context) ([]Unit, error)

	// GetByID ищет единицу измерений по ID.
	//
	// Если не найдена - ошибка ErrNotFound
	GetByID(ctx context.Context, id int64) (Unit, error)
}

// ErrNotFound - Единица измерений не существует
var ErrNotFound = errors.New("единица измерения не найдена")
