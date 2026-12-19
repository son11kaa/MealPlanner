package pgstorage

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mealplanner/services/mealplan/internal/models"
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
		CREATE TABLE IF NOT EXISTS meal_plans (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			start_date TEXT NOT NULL,
			end_date TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS slots (
			id SERIAL PRIMARY KEY,
			plan_id INT NOT NULL REFERENCES meal_plans(id) ON DELETE CASCADE,
			recipe_id TEXT NOT NULL,
			meal_date TEXT NOT NULL,
			meal_type TEXT NOT NULL,
			servings INT NOT NULL,
			is_cooked BOOLEAN NOT NULL DEFAULT FALSE,
			cooked_at TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_slots_meal_date ON slots(meal_date);
		CREATE INDEX IF NOT EXISTS idx_slots_plan_id ON slots(plan_id);
	`)
	return err
}

func (s *PGstorage) CreatePlan(ctx context.Context, p *models.MealPlan) error {
	p.CreatedAt = time.Now().UTC()
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO meal_plans (name, start_date, end_date, created_at)
		VALUES ($1,$2,$3,$4) RETURNING id`, p.Name, p.StartDate, p.EndDate, p.CreatedAt).Scan(&id)
	if err != nil {
		return err
	}
	p.ID = strconv.Itoa(id)
	return nil
}

func (s *PGstorage) GetPlan(ctx context.Context, id string) (*models.MealPlan, error) {
	row := s.pool.QueryRow(ctx, `SELECT id::text, name, start_date, end_date, created_at FROM meal_plans WHERE id = $1`, id)
	var p models.MealPlan
	if err := row.Scan(&p.ID, &p.Name, &p.StartDate, &p.EndDate, &p.CreatedAt); err != nil {
		return nil, err
	}
	slots, err := s.listSlotsByPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Slots = slots
	return &p, nil
}

func (s *PGstorage) ListPlans(ctx context.Context) ([]*models.MealPlan, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, name, start_date, end_date, created_at FROM meal_plans ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var plans []*models.MealPlan
	for rows.Next() {
		var p models.MealPlan
		if err := rows.Scan(&p.ID, &p.Name, &p.StartDate, &p.EndDate, &p.CreatedAt); err != nil {
			return nil, err
		}
		slots, err := s.listSlotsByPlan(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		p.Slots = slots
		plans = append(plans, &p)
	}
	return plans, rows.Err()
}

func (s *PGstorage) listSlotsByPlan(ctx context.Context, planID string) ([]models.Slot, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, plan_id::text, recipe_id, meal_date, meal_type, servings, is_cooked, cooked_at
		FROM slots WHERE plan_id = $1 ORDER BY meal_date, meal_type`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var slots []models.Slot
	for rows.Next() {
		var sl models.Slot
		if err := rows.Scan(&sl.ID, &sl.PlanID, &sl.RecipeID, &sl.MealDate, &sl.MealType, &sl.Servings, &sl.IsCooked, &sl.CookedAt); err != nil {
			return nil, err
		}
		slots = append(slots, sl)
	}
	return slots, rows.Err()
}

func (s *PGstorage) AddSlot(ctx context.Context, sl *models.Slot) error {
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO slots (plan_id, recipe_id, meal_date, meal_type, servings, is_cooked, cooked_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		sl.PlanID, sl.RecipeID, sl.MealDate, sl.MealType, sl.Servings, sl.IsCooked, sl.CookedAt).Scan(&id)
	if err != nil {
		return err
	}
	sl.ID = strconv.Itoa(id)
	return nil
}

func (s *PGstorage) GetSlot(ctx context.Context, id string) (*models.Slot, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id::text, plan_id::text, recipe_id, meal_date, meal_type, servings, is_cooked, cooked_at
		FROM slots WHERE id = $1`, id)
	var sl models.Slot
	if err := row.Scan(&sl.ID, &sl.PlanID, &sl.RecipeID, &sl.MealDate, &sl.MealType, &sl.Servings, &sl.IsCooked, &sl.CookedAt); err != nil {
		return nil, err
	}
	return &sl, nil
}

func (s *PGstorage) MarkCooked(ctx context.Context, id string) (*models.Slot, error) {
	cookedAt := time.Now().UTC().Format(time.RFC3339)
	tag, err := s.pool.Exec(ctx, `UPDATE slots SET is_cooked = true, cooked_at = $2 WHERE id = $1`, id, cookedAt)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("slot not found")
	}
	return s.GetSlot(ctx, id)
}

func (s *PGstorage) ListSlotsByDate(ctx context.Context, date string) ([]models.Slot, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, plan_id::text, recipe_id, meal_date, meal_type, servings, is_cooked, cooked_at
		FROM slots WHERE meal_date = $1 ORDER BY meal_type`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var slots []models.Slot
	for rows.Next() {
		var sl models.Slot
		if err := rows.Scan(&sl.ID, &sl.PlanID, &sl.RecipeID, &sl.MealDate, &sl.MealType, &sl.Servings, &sl.IsCooked, &sl.CookedAt); err != nil {
			return nil, err
		}
		slots = append(slots, sl)
	}
	return slots, rows.Err()
}

func (s *PGstorage) PlanExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM meal_plans WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}
