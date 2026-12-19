package bootstrap

import (
	mealplanapi "github.com/mealplanner/services/mealplan/internal/api/mealplan_api"
	"github.com/mealplanner/services/mealplan/internal/services/mealplanService"
)

func InitMealPlanServiceAPI(svc *mealplanService.MealPlanService) *mealplanapi.MealPlanServiceAPI {
	return mealplanapi.NewMealPlanServiceAPI(svc)
}
