package models

import "time"

type Slot struct {
	ID       string
	PlanID   string
	RecipeID string
	MealDate string
	MealType string
	Servings int32
	IsCooked bool
	CookedAt string
}

type MealPlan struct {
	ID        string
	Name      string
	StartDate string
	EndDate   string
	CreatedAt time.Time
	Slots     []Slot
}

type MealSlotNutrition struct {
	SlotID   string
	MealType string
	RecipeID string
	Servings int32
	Protein  float64
	Fat      float64
	Carbs    float64
	Calories float64
}

type NutritionDay struct {
	Date          string
	Meals         []MealSlotNutrition
	TotalCalories float64
	TotalProtein  float64
	TotalFat      float64
	TotalCarbs    float64
}
