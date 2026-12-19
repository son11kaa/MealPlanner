package models

import "time"

type Ingredient struct {
	ID       string
	Name     string
	Quantity float64
	Unit     string
}

type Recipe struct {
	ID                string
	Name              string
	Description       string
	CookingTime       int32
	Servings          int32
	WeightPerServingG int32
	Ingredients       []Ingredient
	ProteinPer100g    float64
	FatPer100g        float64
	CarbsPer100g      float64
	CaloriesPer100g   float64
	CookedCount       int32
	CreatedAt         time.Time
}

func (r *Recipe) CalculateCalories() {
	r.CaloriesPer100g = 4*r.ProteinPer100g + 9*r.FatPer100g + 4*r.CarbsPer100g
}

type RecipeForPlan struct {
	ID       string
	Name     string
	Servings int32
	Protein  float64
	Fat      float64
	Carbs    float64
	Calories float64
	WeightG  int32
}
