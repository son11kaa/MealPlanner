package recipeService

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/mealplanner/services/recipe/internal/models"
	"github.com/mealplanner/services/recipe/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
)

const recipesListCacheKey = "recipes:list"

type storage interface {
	Create(ctx context.Context, r *models.Recipe) error
	GetByID(ctx context.Context, id string) (*models.Recipe, error)
	List(ctx context.Context) ([]*models.Recipe, error)
	Delete(ctx context.Context, id string) error
	IncrementCookedCount(ctx context.Context, id string) error
}

type RecipeService struct {
	storage storage
	rdb     *redis.Client
}

func NewRecipeService(_ context.Context, storage *pgstorage.PGstorage, rdb *redis.Client) *RecipeService {
	return &RecipeService{storage: storage, rdb: rdb}
}

// NewRecipeServiceWithStorage allows injecting a mock storage in tests.
func NewRecipeServiceWithStorage(storage storage) *RecipeService {
	return &RecipeService{storage: storage}
}

func (s *RecipeService) Create(ctx context.Context, name, description string,
	cookingTime, servings, weightPerServingG int32,
	protein, fat, carbs float64, ingredients []models.Ingredient) (*models.Recipe, error) {

	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if servings <= 0 {
		return nil, fmt.Errorf("servings must be positive")
	}
	for i := range ingredients {
		ingredients[i].ID = strconv.Itoa(i + 1)
	}
	r := &models.Recipe{
		Name:              name,
		Description:       description,
		CookingTime:       cookingTime,
		Servings:          servings,
		WeightPerServingG: weightPerServingG,
		Ingredients:       ingredients,
		ProteinPer100g:    protein,
		FatPer100g:        fat,
		CarbsPer100g:      carbs,
	}
	r.CalculateCalories()
	if err := s.storage.Create(ctx, r); err != nil {
		return nil, err
	}
	s.invalidateListCache(ctx)
	return r, nil
}

func (s *RecipeService) GetByID(ctx context.Context, id string) (*models.Recipe, error) {
	return s.storage.GetByID(ctx, id)
}

func (s *RecipeService) List(ctx context.Context) ([]*models.Recipe, error) {
	if s.rdb != nil {
		if data, err := s.rdb.Get(ctx, recipesListCacheKey).Bytes(); err == nil {
			var list []*models.Recipe
			if json.Unmarshal(data, &list) == nil {
				return list, nil
			}
		}
	}
	list, err := s.storage.List(ctx)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []*models.Recipe{}
	}
	if s.rdb != nil {
		if data, err := json.Marshal(list); err == nil {
			_ = s.rdb.Set(ctx, recipesListCacheKey, data, 30*time.Second).Err()
		}
	}
	return list, nil
}

func (s *RecipeService) Delete(ctx context.Context, id string) error {
	if err := s.storage.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidateListCache(ctx)
	return nil
}

func (s *RecipeService) GetForPlan(ctx context.Context, id string, servings int32) (*models.RecipeForPlan, error) {
	r, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if servings <= 0 {
		servings = r.Servings
	}
	totalWeightG := float64(r.WeightPerServingG * servings)
	factor := totalWeightG / 100.0
	return &models.RecipeForPlan{
		ID:       r.ID,
		Name:     r.Name,
		Servings: servings,
		Protein:  round2(r.ProteinPer100g * factor),
		Fat:      round2(r.FatPer100g * factor),
		Carbs:    round2(r.CarbsPer100g * factor),
		Calories: round2(r.CaloriesPer100g * factor),
		WeightG:  int32(totalWeightG),
	}, nil
}

func (s *RecipeService) IncrementCooked(ctx context.Context, id string) error {
	if err := s.storage.IncrementCookedCount(ctx, id); err != nil {
		return err
	}
	s.invalidateListCache(ctx)
	return nil
}

func (s *RecipeService) invalidateListCache(ctx context.Context) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, recipesListCacheKey).Err()
	}
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
