package main

import (
	"fmt"
	"os"

	"github.com/mealplanner/services/mealplan/config"
	"github.com/mealplanner/services/mealplan/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	rdb := bootstrap.InitRedis(cfg)
	recipeClient := bootstrap.InitRecipeClient(cfg)
	kafkaWriter := bootstrap.InitKafkaWriter(cfg)
	mealPlanService := bootstrap.InitMealPlanService(storage, recipeClient, kafkaWriter, rdb)
	mealPlanApi := bootstrap.InitMealPlanServiceAPI(mealPlanService)

	bootstrap.AppRun(*mealPlanApi, cfg.Server.GRPCPort, cfg.Server.HTTPPort)
}
