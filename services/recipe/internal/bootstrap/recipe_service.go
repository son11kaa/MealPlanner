package bootstrap

import (
	"context"

	"github.com/mealplanner/services/recipe/internal/services/recipeService"
	"github.com/mealplanner/services/recipe/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
)

func InitRecipeService(storage *pgstorage.PGstorage, rdb *redis.Client) *recipeService.RecipeService {
	return recipeService.NewRecipeService(context.Background(), storage, rdb)
}
