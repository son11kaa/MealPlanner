package main

import (
	"fmt"
	"os"

	"github.com/mealplanner/services/recipe/config"
	"github.com/mealplanner/services/recipe/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	rdb := bootstrap.InitRedis(cfg)
	recipeService := bootstrap.InitRecipeService(storage, rdb)
	mealCookedConsumer := bootstrap.InitMealCookedConsumer(cfg, recipeService)
	recipeApi := bootstrap.InitRecipeServiceAPI(recipeService)

	bootstrap.AppRun(*recipeApi, mealCookedConsumer, cfg.Server.GRPCPort, cfg.Server.HTTPPort)
}
