package recipe

import (
	"context"

	"github.com/jackc/pgx/v5"
	"gitverse.ru/Cyclops/PovarNya/internal/database"
)

type Service struct {
	repo               Repository
	transactionManager database.TransactionManager
}

func NewService(r Repository, tm database.TransactionManager) *Service {
	return &Service{
		repo:               r,
		transactionManager: tm,
	}
}

// Create создает рецепт
//
// Возвращает ID созданного рецепта.
//
// Ошибки:
//   - ErrEmptyIngredients = Не указаны ингредиенты (минимальное количество - 1)
//   - ErrAlreadyExists = Рецепт с таким названием уже есть
//   - ErrProductNotFound = Попытка добавить несуществующий ингредиент (продукт)
//   - ErrDuplicateIngredient = Повторное добавление ингредиента в рецепт
//   - ErrInvalidCount = Указано неверное количество ингредиента (должно быть >0)
func (s *Service) Create(ctx context.Context, in CreateInput) (int64, error) {
	if len(in.Ingredients) == 0 {
		return 0, ErrEmptyIngredients
	}

	// Объявляем переменную ID что бы прокинуть ее из анонимной функции work
	id := int64(0)
	// Анонимная функция будет обернута транзакцией внутри ExecInTransaction
	work := func(tx pgx.Tx) error {
		var err error
		id, err = s.repo.CreateRecipe(ctx, tx, in)
		if err != nil {
			return err
		}
		if err = s.repo.CreateIngredients(ctx, tx, id, in.Ingredients); err != nil {
			return err
		}
		return nil
	}

	if err := s.transactionManager.ExecInTransaction(ctx, work); err != nil {
		return 0, err
	}

	return id, nil
}
