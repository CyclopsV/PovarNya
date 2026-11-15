package unit

import "context"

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
	// Возвращает:
	//   - Срез единиц. Если таблица пустая, вернет пустой срез
	//   - Ошибку
	List(ctx context.Context) ([]Unit, error)
}
