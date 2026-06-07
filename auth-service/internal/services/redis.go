package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/misbakhul29/auth-service/internal/config"
)

func GetCache(ctx context.Context, key string, dest any) error {
	val, err := config.RDB.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

func SetCache(ctx context.Context, key string, value any, expiration time.Duration) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return config.RDB.Set(ctx, key, bytes, expiration).Err()
}

func DelCache(ctx context.Context, key string) error {
	return config.RDB.Del(ctx, key).Err()
}

func DelPrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	for {
		var keys []string
		var err error
		keys, cursor, err = config.RDB.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := config.RDB.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		if cursor == 0 {
			break
		}
	}
	return nil
}
