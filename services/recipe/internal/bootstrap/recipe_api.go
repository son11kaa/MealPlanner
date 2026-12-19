package bootstrap

import (
	recipeapi "github.com/mealplanner/services/recipe/internal/api/recipe_api"
	"github.com/mealplanner/services/recipe/internal/services/recipeService"
)

func InitRecipeServiceAPI(svc *recipeService.RecipeService) *recipeapi.RecipeServiceAPI {
	return recipeapi.NewRecipeServiceAPI(svc)
}
