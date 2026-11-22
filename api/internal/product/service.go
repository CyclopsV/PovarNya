package product

import (
	"context"

	"gitverse.ru/Cyclops/PovarNya/internal/unit"
)

type Service struct {
	repo     Repository
	unitRepo unit.Repository
}

func NewService(repo Repository, unitRepo unit.Repository) *Service {
	return &Service{
		repo:     repo,
		unitRepo: unitRepo,
	}
}

// Create создает продукт
//
// Возвращает ID созданного продукта
func (s *Service) Create(ctx context.Context, in CreateInput) (int64, error) {
	u, err := s.unitRepo.GetByID(ctx, in.UnitID)
	if err != nil {
		return 0, err
	}

	switch {
	case u.Name == "штука" && in.UnitWeight == nil:
		return 0, ErrWeightRequired
	case u.Name != "штука" && in.UnitWeight != nil:
		return 0, ErrWeightOnlyForPiece
	}

	return s.repo.Create(ctx, in)
}
