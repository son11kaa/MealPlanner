package mealplanService

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/mealplanner/services/mealplan/internal/client/recipe"
	"github.com/mealplanner/services/mealplan/internal/models"
	pb "github.com/mealplanner/services/mealplan/internal/pb/recipe_api"
	"github.com/mealplanner/services/mealplan/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type storage interface {
	CreatePlan(ctx context.Context, p *models.MealPlan) error
	GetPlan(ctx context.Context, id string) (*models.MealPlan, error)
	ListPlans(ctx context.Context) ([]*models.MealPlan, error)
	AddSlot(ctx context.Context, sl *models.Slot) error
	GetSlot(ctx context.Context, id string) (*models.Slot, error)
	MarkCooked(ctx context.Context, id string) (*models.Slot, error)
	ListSlotsByDate(ctx context.Context, date string) ([]models.Slot, error)
	PlanExists(ctx context.Context, id string) (bool, error)
}

type recipeClient interface {
	GetRecipeByID(ctx context.Context, id string) (*pb.Recipe, error)
}

type kafkaPublisher interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

type MealPlanService struct {
	storage      storage
	recipeClient recipeClient
	kafkaWriter  kafkaPublisher
	rdb          *redis.Client
}

func NewMealPlanService(storage *pgstorage.PGstorage, recipeClient *recipe.Client, kafkaWriter *kafka.Writer, rdb *redis.Client) *MealPlanService {
	return &MealPlanService{storage: storage, recipeClient: recipeClient, kafkaWriter: kafkaWriter, rdb: rdb}
}

func (s *MealPlanService) CreatePlan(ctx context.Context, name, startDate, endDate string) (*models.MealPlan, error) {
	if name == "" || startDate == "" || endDate == "" {
		return nil, fmt.Errorf("name, start_date, end_date required")
	}
	p := &models.MealPlan{Name: name, StartDate: startDate, EndDate: endDate, Slots: []models.Slot{}}
	if err := s.storage.CreatePlan(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *MealPlanService) GetPlan(ctx context.Context, id string) (*models.MealPlan, error) {
	return s.storage.GetPlan(ctx, id)
}

func (s *MealPlanService) ListPlans(ctx context.Context) ([]*models.MealPlan, error) {
	return s.storage.ListPlans(ctx)
}

func (s *MealPlanService) AddSlot(ctx context.Context, planID, recipeID, mealDate, mealType string, servings int32) (*models.Slot, error) {
	exists, err := s.storage.PlanExists(ctx, planID)
	if err != nil || !exists {
		return nil, fmt.Errorf("plan not found")
	}
	if _, err := s.recipeClient.GetRecipeByID(ctx, recipeID); err != nil {
		return nil, fmt.Errorf("recipe not found: %w", err)
	}
	sl := &models.Slot{
		PlanID: planID, RecipeID: recipeID, MealDate: mealDate, MealType: mealType, Servings: servings,
	}
	if err := s.storage.AddSlot(ctx, sl); err != nil {
		return nil, err
	}
	s.invalidateNutritionCache(ctx, mealDate)
	return sl, nil
}

func (s *MealPlanService) MarkCooked(ctx context.Context, slotID string) (*models.Slot, error) {
	sl, err := s.storage.MarkCooked(ctx, slotID)
	if err != nil {
		return nil, err
	}
	event := map[string]string{"recipeId": sl.RecipeID, "slotId": sl.ID}
	data, _ := json.Marshal(event)
	if s.kafkaWriter != nil {
		if err := s.kafkaWriter.WriteMessages(ctx, kafka.Message{Value: data}); err != nil {
			slog.Error("kafka publish error", "err", err)
		} else {
			slog.Info("published meal.cooked", "recipeId", sl.RecipeID, "slotId", sl.ID)
		}
	}
	s.invalidateNutritionCache(ctx, sl.MealDate)
	return sl, nil
}

func (s *MealPlanService) GetNutritionDay(ctx context.Context, date string) (*models.NutritionDay, error) {
	if date == "" {
		return nil, fmt.Errorf("date is required (dd.mm.yyyy)")
	}
	cacheKey := "nutrition:" + date
	if s.rdb != nil {
		if data, err := s.rdb.Get(ctx, cacheKey).Bytes(); err == nil {
			var nd models.NutritionDay
			if json.Unmarshal(data, &nd) == nil {
				return &nd, nil
			}
		}
	}

	slots, err := s.storage.ListSlotsByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	nd := &models.NutritionDay{Date: date, Meals: []models.MealSlotNutrition{}}
	for _, sl := range slots {
		r, err := s.recipeClient.GetRecipeByID(ctx, sl.RecipeID)
		if err != nil {
			slog.Error("get recipe", "id", sl.RecipeID, "err", err)
			continue
		}
		p, f, c, cal := recipe.ScaleNutrition(r, sl.Servings)
		nd.Meals = append(nd.Meals, models.MealSlotNutrition{
			SlotID: sl.ID, MealType: sl.MealType, RecipeID: sl.RecipeID, Servings: sl.Servings,
			Protein: p, Fat: f, Carbs: c, Calories: cal,
		})
		nd.TotalProtein += p
		nd.TotalFat += f
		nd.TotalCarbs += c
		nd.TotalCalories += cal
	}
	nd.TotalProtein = round2(nd.TotalProtein)
	nd.TotalFat = round2(nd.TotalFat)
	nd.TotalCarbs = round2(nd.TotalCarbs)
	nd.TotalCalories = round2(nd.TotalCalories)

	if s.rdb != nil {
		if data, err := json.Marshal(nd); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, data, 60*time.Second).Err()
		}
	}
	return nd, nil
}

func (s *MealPlanService) invalidateNutritionCache(ctx context.Context, date string) {
	if s.rdb != nil && date != "" {
		_ = s.rdb.Del(ctx, "nutrition:"+date).Err()
	}
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
