package recipeService

import (
	"context"
	"fmt"
	"testing"

	"github.com/mealplanner/services/recipe/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockStorage — in-memory storage for unit tests
type mockStorage struct {
	recipes map[string]*models.Recipe
	nextID  int
}

func newMockStorage() *mockStorage {
	return &mockStorage{recipes: make(map[string]*models.Recipe), nextID: 1}
}

func (m *mockStorage) Create(ctx context.Context, r *models.Recipe) error {
	r.ID = fmt.Sprintf("%d", m.nextID)
	m.nextID++
	r.CalculateCalories()
	cp := *r
	cp.Ingredients = append([]models.Ingredient{}, r.Ingredients...)
	m.recipes[r.ID] = &cp
	return nil
}

func (m *mockStorage) GetByID(ctx context.Context, id string) (*models.Recipe, error) {
	r, ok := m.recipes[id]
	if !ok {
		return nil, fmt.Errorf("recipe not found")
	}
	cp := *r
	return &cp, nil
}

func (m *mockStorage) List(ctx context.Context) ([]*models.Recipe, error) {
	var out []*models.Recipe
	for _, r := range m.recipes {
		cp := *r
		out = append(out, &cp)
	}
	return out, nil
}

func (m *mockStorage) Delete(ctx context.Context, id string) error {
	if _, ok := m.recipes[id]; !ok {
		return fmt.Errorf("recipe not found")
	}
	delete(m.recipes, id)
	return nil
}

func (m *mockStorage) IncrementCookedCount(ctx context.Context, id string) error {
	r, ok := m.recipes[id]
	if !ok {
		return fmt.Errorf("recipe not found")
	}
	r.CookedCount++
	return nil
}

func TestCalculateCalories(t *testing.T) {
	r := &models.Recipe{ProteinPer100g: 12, FatPer100g: 6, CarbsPer100g: 15}
	r.CalculateCalories()
	assert.Equal(t, 162.0, r.CaloriesPer100g)
}

func TestCreateValidation(t *testing.T) {
	svc := NewRecipeServiceWithStorage(newMockStorage())
	_, err := svc.Create(context.Background(), "", "d", 40, 4, 180, 12, 6, 15, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name")

	_, err = svc.Create(context.Background(), "Cake", "d", 40, 0, 180, 12, 6, 15, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "servings")
}

func TestCreateSuccess(t *testing.T) {
	svc := NewRecipeServiceWithStorage(newMockStorage())
	ings := []models.Ingredient{
		{Name: "Творог", Quantity: 500, Unit: "g"},
		{Name: "Яйцо", Quantity: 2, Unit: "pieces"},
	}
	r, err := svc.Create(context.Background(), "Запеканка", "desc", 40, 4, 180, 12, 6, 15, ings)
	require.NoError(t, err)
	assert.Equal(t, "1", r.ID)
	assert.Equal(t, 162.0, r.CaloriesPer100g)
	assert.Equal(t, "1", r.Ingredients[0].ID)
	assert.Equal(t, "2", r.Ingredients[1].ID)
}

func TestGetByID(t *testing.T) {
	store := newMockStorage()
	svc := NewRecipeServiceWithStorage(store)
	created, err := svc.Create(context.Background(), "Soup", "d", 20, 2, 250, 5, 3, 10, nil)
	require.NoError(t, err)

	got, err := svc.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Soup", got.Name)

	_, err = svc.GetByID(context.Background(), "999")
	require.Error(t, err)
}

func TestList(t *testing.T) {
	svc := NewRecipeServiceWithStorage(newMockStorage())
	_, _ = svc.Create(context.Background(), "A", "d", 10, 1, 100, 1, 1, 1, nil)
	_, _ = svc.Create(context.Background(), "B", "d", 10, 1, 100, 1, 1, 1, nil)
	list, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestDelete(t *testing.T) {
	svc := NewRecipeServiceWithStorage(newMockStorage())
	created, _ := svc.Create(context.Background(), "X", "d", 10, 1, 100, 1, 1, 1, nil)
	require.NoError(t, svc.Delete(context.Background(), created.ID))
	_, err := svc.GetByID(context.Background(), created.ID)
	require.Error(t, err)
	require.Error(t, svc.Delete(context.Background(), "999"))
}

func TestGetForPlan(t *testing.T) {
	svc := NewRecipeServiceWithStorage(newMockStorage())
	created, err := svc.Create(context.Background(), "Запеканка", "d", 40, 4, 180, 12, 6, 15, nil)
	require.NoError(t, err)

	res, err := svc.GetForPlan(context.Background(), created.ID, 2)
	require.NoError(t, err)
	assert.Equal(t, int32(2), res.Servings)
	assert.Equal(t, 43.2, res.Protein)
	assert.Equal(t, 21.6, res.Fat)
	assert.Equal(t, 54.0, res.Carbs)
	assert.Equal(t, 583.2, res.Calories)
	assert.Equal(t, int32(360), res.WeightG)

	// servings <= 0 → use recipe.servings
	res2, err := svc.GetForPlan(context.Background(), created.ID, 0)
	require.NoError(t, err)
	assert.Equal(t, int32(4), res2.Servings)

	_, err = svc.GetForPlan(context.Background(), "999", 1)
	require.Error(t, err)
}

func TestIncrementCooked(t *testing.T) {
	store := newMockStorage()
	svc := NewRecipeServiceWithStorage(store)
	created, _ := svc.Create(context.Background(), "Y", "d", 10, 1, 100, 1, 1, 1, nil)
	require.NoError(t, svc.IncrementCooked(context.Background(), created.ID))
	got, _ := svc.GetByID(context.Background(), created.ID)
	assert.Equal(t, int32(1), got.CookedCount)
	require.Error(t, svc.IncrementCooked(context.Background(), "999"))
}

func TestRound2(t *testing.T) {
	assert.Equal(t, 43.2, round2(43.20001))
	assert.Equal(t, 583.2, round2(583.1999))
	assert.Equal(t, 0.0, round2(0))
}
