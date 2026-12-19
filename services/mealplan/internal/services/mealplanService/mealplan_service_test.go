package mealplanService

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mealplanner/services/mealplan/internal/models"
	pb "github.com/mealplanner/services/mealplan/internal/pb/recipe_api"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockStorage struct {
	plans  map[string]*models.MealPlan
	slots  map[string]*models.Slot
	nextID int
}

func newMock() *mockStorage {
	return &mockStorage{
		plans:  make(map[string]*models.MealPlan),
		slots:  make(map[string]*models.Slot),
		nextID: 1,
	}
}

func (m *mockStorage) CreatePlan(ctx context.Context, p *models.MealPlan) error {
	p.ID = fmt.Sprintf("%d", m.nextID)
	m.nextID++
	p.CreatedAt = time.Now().UTC()
	cp := *p
	m.plans[p.ID] = &cp
	return nil
}

func (m *mockStorage) GetPlan(ctx context.Context, id string) (*models.MealPlan, error) {
	p, ok := m.plans[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	cp := *p
	return &cp, nil
}

func (m *mockStorage) ListPlans(ctx context.Context) ([]*models.MealPlan, error) {
	var out []*models.MealPlan
	for _, p := range m.plans {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (m *mockStorage) AddSlot(ctx context.Context, sl *models.Slot) error {
	sl.ID = fmt.Sprintf("%d", m.nextID)
	m.nextID++
	cp := *sl
	m.slots[sl.ID] = &cp
	return nil
}

func (m *mockStorage) GetSlot(ctx context.Context, id string) (*models.Slot, error) {
	sl, ok := m.slots[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	cp := *sl
	return &cp, nil
}

func (m *mockStorage) MarkCooked(ctx context.Context, id string) (*models.Slot, error) {
	sl, ok := m.slots[id]
	if !ok {
		return nil, fmt.Errorf("slot not found")
	}
	sl.IsCooked = true
	sl.CookedAt = time.Now().UTC().Format(time.RFC3339)
	cp := *sl
	return &cp, nil
}

func (m *mockStorage) ListSlotsByDate(ctx context.Context, date string) ([]models.Slot, error) {
	var out []models.Slot
	for _, sl := range m.slots {
		if sl.MealDate == date {
			out = append(out, *sl)
		}
	}
	return out, nil
}

func (m *mockStorage) PlanExists(ctx context.Context, id string) (bool, error) {
	_, ok := m.plans[id]
	return ok, nil
}

type mockRecipeClient struct {
	recipes map[string]*pb.Recipe
}

func (m *mockRecipeClient) GetRecipeByID(ctx context.Context, id string) (*pb.Recipe, error) {
	r, ok := m.recipes[id]
	if !ok {
		return nil, fmt.Errorf("recipe not found")
	}
	return r, nil
}

type mockKafka struct {
	messages []kafka.Message
}

func (m *mockKafka) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	m.messages = append(m.messages, msgs...)
	return nil
}

func TestCreatePlanValidation(t *testing.T) {
	svc := &MealPlanService{storage: newMock()}
	_, err := svc.CreatePlan(context.Background(), "", "01.01.2026", "07.01.2026")
	require.Error(t, err)
	_, err = svc.CreatePlan(context.Background(), "Week", "", "07.01.2026")
	require.Error(t, err)
	_, err = svc.CreatePlan(context.Background(), "Week", "01.01.2026", "")
	require.Error(t, err)
}

func TestCreateAndGetPlan(t *testing.T) {
	svc := &MealPlanService{storage: newMock()}
	p, err := svc.CreatePlan(context.Background(), "Week 1", "01.01.2026", "07.01.2026")
	require.NoError(t, err)
	assert.Equal(t, "1", p.ID)

	got, err := svc.GetPlan(context.Background(), p.ID)
	require.NoError(t, err)
	assert.Equal(t, "Week 1", got.Name)

	list, err := svc.ListPlans(context.Background())
	require.NoError(t, err)
	assert.Len(t, list, 1)
}

func TestAddSlot(t *testing.T) {
	store := newMock()
	rc := &mockRecipeClient{recipes: map[string]*pb.Recipe{
		"1": {Id: "1", Name: "Soup", WeightPerServingG: 200, ProteinPer_100G: 10, FatPer_100G: 5, CarbsPer_100G: 20, CaloriesPer_100G: 165},
	}}
	svc := &MealPlanService{storage: store, recipeClient: rc}

	plan, _ := svc.CreatePlan(context.Background(), "W", "01.01.2026", "07.01.2026")
	sl, err := svc.AddSlot(context.Background(), plan.ID, "1", "02.01.2026", "breakfast", 2)
	require.NoError(t, err)
	assert.Equal(t, "1", sl.RecipeID)
	assert.Equal(t, int32(2), sl.Servings)

	_, err = svc.AddSlot(context.Background(), "999", "1", "02.01.2026", "lunch", 1)
	require.Error(t, err)

	_, err = svc.AddSlot(context.Background(), plan.ID, "999", "02.01.2026", "lunch", 1)
	require.Error(t, err)
}

func TestMarkCooked(t *testing.T) {
	store := newMock()
	rc := &mockRecipeClient{recipes: map[string]*pb.Recipe{"1": {Id: "1"}}}
	kw := &mockKafka{}
	svc := &MealPlanService{storage: store, recipeClient: rc, kafkaWriter: kw}

	plan, _ := svc.CreatePlan(context.Background(), "W", "01.01.2026", "07.01.2026")
	sl, _ := svc.AddSlot(context.Background(), plan.ID, "1", "02.01.2026", "breakfast", 2)

	got, err := svc.MarkCooked(context.Background(), sl.ID)
	require.NoError(t, err)
	assert.True(t, got.IsCooked)
	assert.Len(t, kw.messages, 1)

	_, err = svc.MarkCooked(context.Background(), "999")
	require.Error(t, err)
}

func TestGetNutritionDay(t *testing.T) {
	store := newMock()
	rc := &mockRecipeClient{recipes: map[string]*pb.Recipe{
		"1": {
			Id: "1", Name: "Запеканка", WeightPerServingG: 180,
			ProteinPer_100G: 12, FatPer_100G: 6, CarbsPer_100G: 15, CaloriesPer_100G: 162,
		},
	}}
	svc := &MealPlanService{storage: store, recipeClient: rc}

	_, err := svc.GetNutritionDay(context.Background(), "")
	require.Error(t, err)

	plan, _ := svc.CreatePlan(context.Background(), "W", "01.01.2026", "07.01.2026")
	_, _ = svc.AddSlot(context.Background(), plan.ID, "1", "02.01.2026", "breakfast", 2)

	nd, err := svc.GetNutritionDay(context.Background(), "02.01.2026")
	require.NoError(t, err)
	assert.Equal(t, "02.01.2026", nd.Date)
	assert.Len(t, nd.Meals, 1)
	assert.Equal(t, 43.2, nd.Meals[0].Protein)
	assert.Equal(t, 583.2, nd.TotalCalories)
}

func TestRound2Mealplan(t *testing.T) {
	assert.Equal(t, 43.2, round2(43.20001))
	assert.Equal(t, 0.0, round2(0))
}
