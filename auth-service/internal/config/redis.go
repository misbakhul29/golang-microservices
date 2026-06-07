package config

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	RDB *redis.Client
	Ctx = context.Background()
)

func ConnectRedis() error {
	RDB = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", Cfg.RedisHost, Cfg.RedisPort),
		Password:     Cfg.RedisPassword,
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 5,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	_, err := RDB.Ping(Ctx).Result()
	if err != nil {
		return err
	}

	return nil
}
