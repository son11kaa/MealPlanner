package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mealplanner/services/mealplan/config"
	"github.com/redis/go-redis/v9"
)

func InitRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Warn("redis ping failed", "err", err)
	} else {
		slog.Info("redis connected", "addr", fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port))
	}
	return rdb
}
