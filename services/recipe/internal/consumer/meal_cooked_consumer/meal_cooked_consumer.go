package meal_cooked_consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

type processor interface {
	HandleMealCooked(ctx context.Context, recipeID string) error
}

type MealCookedConsumer struct {
	processor processor
	brokers   []string
	topic     string
}

func NewMealCookedConsumer(processor processor, brokers []string, topic string) *MealCookedConsumer {
	return &MealCookedConsumer{processor: processor, brokers: brokers, topic: topic}
}

func (c *MealCookedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		Topic:    c.topic,
		GroupID:  "recipe-service",
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer r.Close()
	slog.Info("kafka consumer started", "topic", c.topic)
	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("kafka read error", "err", err)
			time.Sleep(time.Second)
			continue
		}
		var event struct {
			RecipeID string `json:"recipeId"`
			SlotID   string `json:"slotId"`
		}
		if err := json.Unmarshal(m.Value, &event); err != nil {
			continue
		}
		if event.RecipeID == "" {
			continue
		}
		if err := c.processor.HandleMealCooked(ctx, event.RecipeID); err != nil {
			slog.Error("handle meal.cooked", "recipeId", event.RecipeID, "err", err)
		} else {
			slog.Info("incremented cookedCount", "recipeId", event.RecipeID)
		}
	}
}

func (c *MealCookedConsumer) String() string {
	return fmt.Sprintf("MealCookedConsumer(%s)", c.topic)
}
