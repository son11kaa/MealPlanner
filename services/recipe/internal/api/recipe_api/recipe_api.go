package recipe_api

import (
	"context"

	"github.com/mealplanner/services/recipe/internal/models"
	pb "github.com/mealplanner/services/recipe/internal/pb/recipe_api"
	"github.com/mealplanner/services/recipe/internal/services/recipeService"
)

type recipeServiceIface interface {
	Create(ctx context.Context, name, description string, cookingTime, servings, weightPerServingG int32,
		protein, fat, carbs float64, ingredients []models.Ingredient) (*models.Recipe, error)
	GetByID(ctx context.Context, id string) (*models.Recipe, error)
	List(ctx context.Context) ([]*models.Recipe, error)
	Delete(ctx context.Context, id string) error
	GetForPlan(ctx context.Context, id string, servings int32) (*models.RecipeForPlan, error)
	IncrementCooked(ctx context.Context, id string) error
}

// RecipeServiceAPI implements pb.RecipeServiceServer
type RecipeServiceAPI struct {
	pb.UnimplementedRecipeServiceServer
	svc recipeServiceIface
}

func NewRecipeServiceAPI(svc *recipeService.RecipeService) *RecipeServiceAPI {
	return &RecipeServiceAPI{svc: svc}
}

func (a *RecipeServiceAPI) Health(ctx context.Context, _ *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{Status: "ok"}, nil
}

func (a *RecipeServiceAPI) ListRecipes(ctx context.Context, _ *pb.ListRecipesRequest) (*pb.ListRecipesResponse, error) {
	list, err := a.svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Recipe, 0, len(list))
	for _, r := range list {
		out = append(out, toPBRecipe(r))
	}
	return &pb.ListRecipesResponse{Recipes: out}, nil
}

func (a *RecipeServiceAPI) CreateRecipe(ctx context.Context, req *pb.CreateRecipeRequest) (*pb.Recipe, error) {
	ings := make([]models.Ingredient, 0, len(req.Ingredients))
	for _, i := range req.Ingredients {
		ings = append(ings, models.Ingredient{Name: i.Name, Quantity: i.Quantity, Unit: i.Unit})
	}
	r, err := a.svc.Create(ctx, req.Name, req.Description, req.CookingTime, req.Servings,
		req.WeightPerServingG, req.ProteinPer_100G, req.FatPer_100G, req.CarbsPer_100G, ings)
	if err != nil {
		return nil, err
	}
	return toPBRecipe(r), nil
}

func (a *RecipeServiceAPI) GetRecipe(ctx context.Context, req *pb.GetRecipeRequest) (*pb.Recipe, error) {
	r, err := a.svc.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return toPBRecipe(r), nil
}

func (a *RecipeServiceAPI) DeleteRecipe(ctx context.Context, req *pb.DeleteRecipeRequest) (*pb.DeleteRecipeResponse, error) {
	if err := a.svc.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &pb.DeleteRecipeResponse{}, nil
}

func (a *RecipeServiceAPI) GetRecipeForPlan(ctx context.Context, req *pb.GetRecipeForPlanRequest) (*pb.RecipeForPlan, error) {
	r, err := a.svc.GetForPlan(ctx, req.Id, req.Servings)
	if err != nil {
		return nil, err
	}
	return &pb.RecipeForPlan{
		Id: r.ID, Name: r.Name, Servings: r.Servings,
		Protein: r.Protein, Fat: r.Fat, Carbs: r.Carbs, Calories: r.Calories, WeightG: r.WeightG,
	}, nil
}

func (a *RecipeServiceAPI) GetRecipeByID(ctx context.Context, req *pb.GetRecipeByIDRequest) (*pb.Recipe, error) {
	r, err := a.svc.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return toPBRecipe(r), nil
}

func toPBRecipe(r *models.Recipe) *pb.Recipe {
	ings := make([]*pb.Ingredient, 0, len(r.Ingredients))
	for _, i := range r.Ingredients {
		ings = append(ings, &pb.Ingredient{Id: i.ID, Name: i.Name, Quantity: i.Quantity, Unit: i.Unit})
	}
	return &pb.Recipe{
		Id: r.ID, Name: r.Name, Description: r.Description,
		CookingTime: r.CookingTime, Servings: r.Servings, WeightPerServingG: r.WeightPerServingG,
		Ingredients: ings,
		ProteinPer_100G: r.ProteinPer100g, FatPer_100G: r.FatPer100g, CarbsPer_100G: r.CarbsPer100g,
		CaloriesPer_100G: r.CaloriesPer100g, CookedCount: r.CookedCount,
	}
}
