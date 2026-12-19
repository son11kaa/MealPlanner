package bootstrap

import (
	"fmt"

	"github.com/mealplanner/services/mealplan/config"
	"github.com/mealplanner/services/mealplan/internal/client/recipe"
	"github.com/mealplanner/services/mealplan/internal/services/mealplanService"
	"github.com/mealplanner/services/mealplan/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

func InitRecipeClient(cfg *config.Config) *recipe.Client {
	client, err := recipe.NewClient(cfg.RecipeService.Address)
	if err != nil {
		panic(fmt.Sprintf("recipe client: %v", err))
	}
	return client
}

func InitKafkaWriter(cfg *config.Config) *kafka.Writer {
	return &kafka.Writer{
		Addr:     kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
		Topic:    cfg.Kafka.MealCookedTopic,
		Balancer: &kafka.LeastBytes{},
	}
}

func InitMealPlanService(storage *pgstorage.PGstorage, recipeClient *recipe.Client, kw *kafka.Writer, rdb *redis.Client) *mealplanService.MealPlanService {
	return mealplanService.NewMealPlanService(storage, recipeClient, kw, rdb)
}
