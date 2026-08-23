package limiter

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/Shubham-rawat0/ratelimiter/database"
	"github.com/redis/go-redis/v9"
)

func UpdateUserToken(userId string, token float64) error {
	ctx := context.Background()

	pipe := database.RedisDB.TxPipeline()

	pipe.HSet(ctx, "rate_limit:"+userId, map[string]interface{}{
		"token":       token,
		"lastUpdated": time.Now().UnixNano(),
	})

	pipe.Expire(ctx, "rate_limit:"+userId, time.Hour)

	_, err := pipe.Exec(ctx)
	fmt.Printf("user %s has %v token last updated at %v", userId, token, time.Now())

	return err
}

func GetUser(identifier string) (float64, int64, error) {
	ctx := context.Background()

	result, err := database.RedisDB.HGetAll(
		ctx,
		"rate_limit:"+identifier,
	).Result()

	if err != nil {
		return 0, 0, err
	}

	if len(result) == 0 {
		return 0, 0, redis.Nil
	}

	token, err := strconv.ParseFloat(result["token"], 64)
	if err != nil {
		return 0, 0, err
	}

	lastUpdated, err := strconv.ParseInt(
		result["lastUpdated"],
		10,
		64,
	)
	if err != nil {
		return 0, 0, err
	}

	return token, lastUpdated, nil
}

var userLock sync.Map

func getUserLock(userId string) *sync.Mutex {
	lock, _ := userLock.LoadOrStore(userId, &sync.Mutex{})
	return lock.(*sync.Mutex)
}
