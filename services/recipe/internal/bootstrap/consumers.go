package bootstrap

import (
	"context"
	"fmt"

	"github.com/mealplanner/services/recipe/config"
	mealcookedconsumer "github.com/mealplanner/services/recipe/internal/consumer/meal_cooked_consumer"
	"github.com/mealplanner/services/recipe/internal/services/recipeService"
)

type mealCookedProcessor struct {
	svc *recipeService.RecipeService
}

func (p *mealCookedProcessor) HandleMealCooked(ctx context.Context, recipeID string) error {
	return p.svc.IncrementCooked(ctx, recipeID)
}

func InitMealCookedConsumer(cfg *config.Config, svc *recipeService.RecipeService) *mealcookedconsumer.MealCookedConsumer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	proc := &mealCookedProcessor{svc: svc}
	return mealcookedconsumer.NewMealCookedConsumer(proc, brokers, cfg.Kafka.MealCookedTopic)
}
