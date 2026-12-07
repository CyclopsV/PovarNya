package recipe

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	repo Repository
	pool *pgxpool.Pool
}

func NewService(r Repository, p *pgxpool.Pool) *Service {
	return &Service{
		repo: r,
		pool: p,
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

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	id, err := s.repo.CreateRecipe(ctx, tx, in)
	if err != nil {
		return 0, err
	}

	if err = s.repo.CreateIngredients(ctx, tx, id, in.Ingredients); err != nil {
		return 0, err
	}

	return id, tx.Commit(ctx)
}
