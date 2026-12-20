package recipe_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"gitverse.ru/Cyclops/PovarNya/internal/database"
	"gitverse.ru/Cyclops/PovarNya/internal/recipe"
)

// FakeRepository - Фейковый репозиторий для тестов без БД.
type FakeRepository struct {
	mu             sync.Mutex
	recipes        map[int64]recipe.CreateInput
	ingredients    map[int64][]recipe.CreateInputIngredient
	errRecipe      error
	errIngredients error
}

// Проверка соответствует ли фейковый репозиторий настоящему.
var _ recipe.Repository = (*FakeRepository)(nil)

func NewFakeRepository() *FakeRepository {
	return &FakeRepository{
		recipes:     make(map[int64]recipe.CreateInput),
		ingredients: make(map[int64][]recipe.CreateInputIngredient),
		errRecipe:   nil,
	}
}

func (fr *FakeRepository) CreateRecipe(ctx context.Context, tx pgx.Tx, in recipe.CreateInput) (int64, error) {
	if fr.errRecipe != nil {
		return 0, fr.errRecipe
	}
	fr.mu.Lock()
	defer fr.mu.Unlock()
	for _, v := range fr.recipes {
		if v.Name == in.Name {
			return 0, recipe.ErrAlreadyExists
		}
	}
	id := int64(len(fr.recipes) + 1)
	// Добавляем рецепт без ингредиентов
	in.Ingredients = make([]recipe.CreateInputIngredient, 0)
	fr.recipes[id] = in
	return id, nil
}

func (fr *FakeRepository) CreateIngredients(ctx context.Context, tx pgx.Tx, recipeID int64, ings []recipe.CreateInputIngredient) error {
	if fr.errIngredients != nil {
		return fr.errIngredients
	}
	fr.mu.Lock()
	defer fr.mu.Unlock()
	fr.ingredients[recipeID] = slices.Clone(ings)
	return nil
}

// TODO: Реализовать тестовую функцию аналогичную PostgresRepository.GetByID()
func (fr *FakeRepository) GetByID(ctx context.Context, id int64) (recipe.Recipe, error) {
	panic("Тест FakeRepository.GetByID() не реализован. Вызов запрещен.")
}

// FakeTransactionManager - Фейковый менеджер транзакций.
type FakeTransactionManager struct {
}

// Проверка соответствует ли фейковый менеджер транзакций настоящему.
var _ database.TransactionManager = (*FakeTransactionManager)(nil)

func NewFakeTransactionManager() *FakeTransactionManager {
	return &FakeTransactionManager{}
}

func (ftm *FakeTransactionManager) ExecInTransaction(ctx context.Context, work func(pgx.Tx) error) error {
	return work(nil)
}

// TestServiceCreate_Success проверяет создание рецепта с ингредиентами в одной транзакции:
//   - рецепт сохраняется с корректным ID
//   - ингредиенты сохраняются отдельной записью в фейке
func TestServiceCreate_Success(t *testing.T) {
	// Входящие значения
	in := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{{ProductID: 1, Count: 1}},
	}

	// Целевые значения
	currentID := int64(1)
	want := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{},
	}

	r := NewFakeRepository()
	tm := NewFakeTransactionManager()

	s := recipe.NewService(r, tm)

	id, err := s.Create(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if id != currentID {
		t.Fatalf("Целевой ID:%d, созданный ID:%d", currentID, id)
	}
	if !reflect.DeepEqual(r.recipes[currentID], want) {
		t.Fatalf("Создан некорректный рецепт. Ожидаемы: %+v. Создан: %+v", want, r.recipes[currentID])
	}

	if len(r.ingredients[currentID]) != 1 {
		t.Errorf("В хранилище сохранено не 1 ингредиент: %+v", r.ingredients)
	}
	if r.ingredients[currentID][0].ProductID != 1 || r.ingredients[currentID][0].Count != 1 {
		t.Errorf("Сохранен некорректный ингредиент: %+v", r.ingredients[currentID][0])
	}
}

// TestServiceCreate_EmptyIngredients проверяет отказ сервиса при пустом списке ингредиентов:
//   - возвращается ErrEmptyIngredients, ID равен 0
//   - репозиторий не вызывается: хранилища фейка остаются пустыми
func TestServiceCreate_EmptyIngredients(t *testing.T) {
	// Входящие значения
	in := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{},
	}

	// Целевые значения
	want := recipe.ErrEmptyIngredients

	r := NewFakeRepository()
	tm := NewFakeTransactionManager()

	s := recipe.NewService(r, tm)

	id, err := s.Create(context.Background(), in)
	if err == nil {
		t.Fatal("Создан рецепт без ошибки")
	}
	if id != 0 {
		t.Fatalf("Был возвращен ID: %d", id)
	}
	if len(r.recipes) > 0 || len(r.ingredients) > 0 {
		t.Fatal("Была произведена запись в репозиторий")
	}
	if !errors.Is(err, want) {
		t.Errorf("Нецелевая ошибка. Ожидаемая ошибка: %v. Возникшая ошибка %v", want, err)
	}
}

// TestServiceCreate_AlreadyExists проверяет отказ сервиса при дублировании рецепта:
//   - возвращается ErrAlreadyExists, ID равен 0
//   - хранилища не должны измениться
func TestServiceCreate_AlreadyExists(t *testing.T) {
	// Входящие значения
	in := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{{ProductID: 1, Count: 1}},
	}

	// Целевые значения
	want := recipe.ErrAlreadyExists

	r := NewFakeRepository()
	tm := NewFakeTransactionManager()

	s := recipe.NewService(r, tm)

	// Создание оригинала
	if _, err := s.Create(context.Background(), in); err != nil {
		t.Fatalf("Не удалось создать оригинал рецепта. %v", err)
	}

	// Создание дубликата
	id, err := s.Create(context.Background(), in)
	if err == nil {
		t.Fatal("Создан рецепт-дубликат без ошибки")
	}
	if id != 0 {
		t.Fatalf("Был возвращен ID: %d", id)
	}
	if len(r.recipes) != 1 || len(r.ingredients) != 1 {
		t.Fatal("Была произведена запись в репозиторий")
	}
	if !errors.Is(err, want) {
		t.Errorf("Нецелевая ошибка. Ожидаемая ошибка: %v. Возникшая ошибка %v", want, err)
	}
}

// TestServiceCreate_RepositoryError проверяет поломку репозитория:
//   - возвращается указанная ошибка FakeRepository.errRecipe, ID равен 0
//   - хранилища не должны измениться
func TestServiceCreate_RepositoryError(t *testing.T) {
	// Входящие значения
	in := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{{ProductID: 1, Count: 1}},
	}

	// Целевые значения
	want := errors.New("тестовая ошибка - сломался репозиторий рецептов")

	r := NewFakeRepository()
	r.errRecipe = want
	tm := NewFakeTransactionManager()

	s := recipe.NewService(r, tm)

	id, err := s.Create(context.Background(), in)
	if err == nil {
		t.Fatal("Ошибка не возникла")
	}
	if id != 0 {
		t.Fatalf("Был возвращен ID: %d", id)
	}
	if !errors.Is(err, want) {
		t.Errorf("Возвращена неожиданная ошибка. Ожидаемая: %v. Возвращена: %v", want, err)
	}
	if len(r.recipes) > 0 || len(r.ingredients) > 0 {
		t.Error("Была произведена запись в репозиторий")
	}
}

// TestServiceCreate_IngredientsError проверяет проброс ошибки создания ингредиентов сервисом:
//   - возвращается ошибка репозитория без подмены, ID равен 0
//   - рецепт успел записаться (отката в фейке нет), ингредиенты не записаны
func TestServiceCreate_IngredientsError(t *testing.T) {
	// Входящие значения
	in := recipe.CreateInput{
		Name:         "Тест",
		Instructions: json.RawMessage(`{"step":"Шаг для тестового рецепта"}`),
		Ingredients:  []recipe.CreateInputIngredient{{ProductID: 1, Count: 1}},
	}

	// Целевые значения
	want := errors.New("тестовая ошибка - сломался репозиторий ингридиентов")

	r := NewFakeRepository()
	r.errIngredients = want
	tm := NewFakeTransactionManager()

	s := recipe.NewService(r, tm)

	id, err := s.Create(context.Background(), in)
	if err == nil {
		t.Fatal("Ошибка не возникла")
	}
	if id != 0 {
		t.Fatalf("Был возвращен ID: %d", id)
	}
	if !errors.Is(err, want) {
		t.Errorf("Возвращена неожиданная ошибка. Ожидаемая: %v. Возвращена: %v", want, err)
	}
	if len(r.recipes) != 1 {
		t.Error("Произошло непредвиденное изменение хранилища рецептов")
	}
	if len(r.ingredients) > 0 {
		t.Fatal("Произведена запись в хранилище ингридиентов")
	}
}
