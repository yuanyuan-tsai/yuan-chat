package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
	"yuan_chat/internal/config"
	"yuan_chat/pkg/zlog"

	"github.com/go-redis/redis/v8"
)

var redisClient *redis.Client
var ctx = context.Background()

func init() {
	config := config.GetConfig().RedisConfig
	host := config.Host
	port := config.Port
	password := config.Password
	db := config.DB
	addr := host + ":" + strconv.Itoa(port)

	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

// SetKeyEx sets a key-value pair in Redis with an expiration time.
func SetKeyEx(key string, value string, timeout time.Duration) error {
	err := redisClient.Set(ctx, key, value, timeout).Err()
	if err != nil {
		return err
	}
	return nil
}

func GetKey(key string) (string, error) {
	val, err := redisClient.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			zlog.Info(fmt.Sprintf("The key %s does not exist", key))
			return "", nil
		}
		return "", err
	}
	return val, nil
}

// NIE : Nil Is Error

// if the key does not exist, err != nil
func GetKeyNIE(key string) (string, error) {
	val, err := redisClient.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

func GetKeyWithPrefixNIE(prefix string) (string, error) {
	var keys []string
	var err error

	keys, err = redisClient.Keys(ctx, prefix+"*").Result()
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", redis.Nil
	}

	if len(keys) == 1 {
		zlog.Info(fmt.Sprintf("Successfully found the relevant prefix key : %v", keys[0]))
		return keys[0], nil
	} else {
		zlog.Error("Search abnormal : multiple keys with the same prefix")
		return "", errors.New("search abnormal : multiple keys with the same prefix")
	}
}

func GetKeyWithSuffixNIE(suffix string) (string, error) {
	var keys []string
	var err error

	keys, err = redisClient.Keys(ctx, "*"+suffix).Result()
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", redis.Nil
	}

	if len(keys) == 1 {
		zlog.Info(fmt.Sprintf("Successfully found the relevant suffix key : %v", keys[0]))
		return keys[0], nil
	} else {
		zlog.Error("Search abnormal : multiple keys with the same suffix")
		return "", errors.New("search abnormal : multiple keys with the same suffix")
	}
}

func DeleteKey(key string) error {
	_, err := redisClient.Del(ctx, key).Result()
	if err != nil {
		return err
	}

	return nil
}

func DeleteKeysWithPattern(pattern string) error {
	keys, err := redisClient.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		_, err = redisClient.Del(ctx, keys...).Result()
		if err != nil {
			zlog.Error(fmt.Sprintf("Failed to delete keys %v: %v", keys, err))
			return err
		}

		zlog.Info(fmt.Sprintf("Successfully deleted relevant keys: %v", keys))
	}

	return nil
}

func DeleteKeysWithPrefix(prefix string) error {
	keys, err := redisClient.Keys(ctx, prefix+"*").Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		_, err = redisClient.Del(ctx, keys...).Result()
		if err != nil {
			zlog.Error(fmt.Sprintf("Failed to delete keys %v: %v", keys, err))
			return err
		}

		zlog.Info(fmt.Sprintf("Successfully deleted keys with prefix %s: %v", prefix, keys))
	}

	return nil
}

func DeleteKeysWithSuffix(suffix string) error {
	keys, err := redisClient.Keys(ctx, "*"+suffix).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		_, err = redisClient.Del(ctx, keys...).Result()
		if err != nil {
			zlog.Error(fmt.Sprintf("Failed to delete keys %v: %v", keys, err))
			return err
		}

		zlog.Info(fmt.Sprintf("Successfully deleted keys with suffix %s: %v", suffix, keys))
	}

	return nil
}

func DeleteAllKeys() error {
	var cursor uint64
	for {
		keys, nextCursor, err := redisClient.Scan(ctx, cursor, "*", 0).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			_, err := redisClient.Del(ctx, keys...).Result()
			if err != nil {
				return err
			}
		}

		if nextCursor == 0 {
			break
		}

		cursor = nextCursor
	}
	return nil
}
