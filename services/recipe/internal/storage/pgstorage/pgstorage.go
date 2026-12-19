package pgstorage

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mealplanner/services/recipe/internal/models"
)

type PGstorage struct {
	pool *pgxpool.Pool
}

func NewPGStorge(connectionString string) (*PGstorage, error) {
	pool, err := pgxpool.New(context.Background(), connectionString)
	if err != nil {
		return nil, err
	}
	s := &PGstorage{pool: pool}
	if err := s.migrate(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *PGstorage) migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS recipes (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			cooking_time INT NOT NULL,
			servings INT NOT NULL,
			weight_per_serving_g INT NOT NULL,
			ingredients JSONB NOT NULL DEFAULT '[]',
			protein_per_100g DOUBLE PRECISION NOT NULL,
			fat_per_100g DOUBLE PRECISION NOT NULL,
			carbs_per_100g DOUBLE PRECISION NOT NULL,
			calories_per_100g DOUBLE PRECISION NOT NULL,
			cooked_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

func (s *PGstorage) Create(ctx context.Context, r *models.Recipe) error {
	r.CalculateCalories()
	r.CreatedAt = time.Now().UTC()
	ings, err := json.Marshal(r.Ingredients)
	if err != nil {
		return err
	}
	var id int
	err = s.pool.QueryRow(ctx, `
		INSERT INTO recipes (
			name, description, cooking_time, servings, weight_per_serving_g,
			ingredients, protein_per_100g, fat_per_100g, carbs_per_100g, calories_per_100g, cooked_count, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id`,
		r.Name, r.Description, r.CookingTime, r.Servings, r.WeightPerServingG,
		ings, r.ProteinPer100g, r.FatPer100g, r.CarbsPer100g, r.CaloriesPer100g, r.CookedCount, r.CreatedAt,
	).Scan(&id)
	if err != nil {
		return err
	}
	r.ID = strconv.Itoa(id)
	// sequential ingredient ids: 1, 2, 3...
	for i := range r.Ingredients {
		r.Ingredients[i].ID = strconv.Itoa(i + 1)
	}
	// persist updated ingredient ids
	ings, _ = json.Marshal(r.Ingredients)
	_, _ = s.pool.Exec(ctx, `UPDATE recipes SET ingredients = $1 WHERE id = $2`, ings, id)
	return nil
}

func (s *PGstorage) GetByID(ctx context.Context, id string) (*models.Recipe, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id::text, name, description, cooking_time, servings, weight_per_serving_g,
			ingredients, protein_per_100g, fat_per_100g, carbs_per_100g, calories_per_100g, cooked_count, created_at
		FROM recipes WHERE id = $1`, id)
	var r models.Recipe
	var ings []byte
	if err := row.Scan(&r.ID, &r.Name, &r.Description, &r.CookingTime, &r.Servings, &r.WeightPerServingG,
		&ings, &r.ProteinPer100g, &r.FatPer100g, &r.CarbsPer100g, &r.CaloriesPer100g, &r.CookedCount, &r.CreatedAt); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(ings, &r.Ingredients)
	return &r, nil
}

func (s *PGstorage) List(ctx context.Context) ([]*models.Recipe, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, name, description, cooking_time, servings, weight_per_serving_g,
			ingredients, protein_per_100g, fat_per_100g, carbs_per_100g, calories_per_100g, cooked_count, created_at
		FROM recipes ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.Recipe
	for rows.Next() {
		var r models.Recipe
		var ings []byte
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.CookingTime, &r.Servings, &r.WeightPerServingG,
			&ings, &r.ProteinPer100g, &r.FatPer100g, &r.CarbsPer100g, &r.CaloriesPer100g, &r.CookedCount, &r.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(ings, &r.Ingredients)
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (s *PGstorage) Delete(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM recipes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("recipe not found")
	}
	return nil
}

func (s *PGstorage) IncrementCookedCount(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE recipes SET cooked_count = cooked_count + 1 WHERE id = $1`, id)
	return err
}
