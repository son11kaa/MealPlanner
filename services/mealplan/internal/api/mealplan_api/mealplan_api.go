package mealplan_api

import (
	"context"
	"time"

	"github.com/mealplanner/services/mealplan/internal/models"
	pb "github.com/mealplanner/services/mealplan/internal/pb/mealplan_api"
	"github.com/mealplanner/services/mealplan/internal/services/mealplanService"
)

type mealPlanServiceIface interface {
	CreatePlan(ctx context.Context, name, startDate, endDate string) (*models.MealPlan, error)
	GetPlan(ctx context.Context, id string) (*models.MealPlan, error)
	ListPlans(ctx context.Context) ([]*models.MealPlan, error)
	AddSlot(ctx context.Context, planID, recipeID, mealDate, mealType string, servings int32) (*models.Slot, error)
	MarkCooked(ctx context.Context, slotID string) (*models.Slot, error)
	GetNutritionDay(ctx context.Context, date string) (*models.NutritionDay, error)
}

// MealPlanServiceAPI implements pb.MealPlanServiceServer
type MealPlanServiceAPI struct {
	pb.UnimplementedMealPlanServiceServer
	svc mealPlanServiceIface
}

func NewMealPlanServiceAPI(svc *mealplanService.MealPlanService) *MealPlanServiceAPI {
	return &MealPlanServiceAPI{svc: svc}
}

func (a *MealPlanServiceAPI) Health(ctx context.Context, _ *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{Status: "ok"}, nil
}

func (a *MealPlanServiceAPI) GetNutritionDay(ctx context.Context, req *pb.GetNutritionDayRequest) (*pb.NutritionDay, error) {
	nd, err := a.svc.GetNutritionDay(ctx, req.Date)
	if err != nil {
		return nil, err
	}
	meals := make([]*pb.MealSlot, 0, len(nd.Meals))
	for _, m := range nd.Meals {
		meals = append(meals, &pb.MealSlot{
			SlotId: m.SlotID, MealType: m.MealType, RecipeId: m.RecipeID, Servings: m.Servings,
			Protein: m.Protein, Fat: m.Fat, Carbs: m.Carbs, Calories: m.Calories,
		})
	}
	return &pb.NutritionDay{
		Date: nd.Date, Meals: meals,
		TotalCalories: nd.TotalCalories, TotalProtein: nd.TotalProtein,
		TotalFat: nd.TotalFat, TotalCarbs: nd.TotalCarbs,
	}, nil
}

func (a *MealPlanServiceAPI) ListMealPlans(ctx context.Context, _ *pb.ListMealPlansRequest) (*pb.ListMealPlansResponse, error) {
	plans, err := a.svc.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.MealPlan, 0, len(plans))
	for _, p := range plans {
		out = append(out, toPBPlan(p))
	}
	return &pb.ListMealPlansResponse{Plans: out}, nil
}

func (a *MealPlanServiceAPI) CreateMealPlan(ctx context.Context, req *pb.CreateMealPlanRequest) (*pb.MealPlan, error) {
	p, err := a.svc.CreatePlan(ctx, req.Name, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	return toPBPlan(p), nil
}

func (a *MealPlanServiceAPI) GetMealPlan(ctx context.Context, req *pb.GetMealPlanRequest) (*pb.MealPlan, error) {
	p, err := a.svc.GetPlan(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return toPBPlan(p), nil
}

func (a *MealPlanServiceAPI) AddSlot(ctx context.Context, req *pb.AddSlotRequest) (*pb.Slot, error) {
	sl, err := a.svc.AddSlot(ctx, req.Id, req.RecipeId, req.MealDate, req.MealType, req.Servings)
	if err != nil {
		return nil, err
	}
	return toPBSlot(sl), nil
}

func (a *MealPlanServiceAPI) MarkSlotCooked(ctx context.Context, req *pb.MarkSlotCookedRequest) (*pb.Slot, error) {
	sl, err := a.svc.MarkCooked(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return toPBSlot(sl), nil
}

func toPBPlan(p *models.MealPlan) *pb.MealPlan {
	slots := make([]*pb.Slot, 0, len(p.Slots))
	for i := range p.Slots {
		slots = append(slots, toPBSlot(&p.Slots[i]))
	}
	createdAt := p.CreatedAt.Format(time.RFC3339)
	return &pb.MealPlan{
		Id: p.ID, Name: p.Name, StartDate: p.StartDate, EndDate: p.EndDate,
		CreatedAt: createdAt, Slots: slots,
	}
}

func toPBSlot(sl *models.Slot) *pb.Slot {
	return &pb.Slot{
		Id: sl.ID, PlanId: sl.PlanID, RecipeId: sl.RecipeID,
		MealDate: sl.MealDate, MealType: sl.MealType, Servings: sl.Servings,
		IsCooked: sl.IsCooked, CookedAt: sl.CookedAt,
	}
}
