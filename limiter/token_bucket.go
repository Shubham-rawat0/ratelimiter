package limiter

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Payload struct {
	userID      uuid.UUID
	token       int
	lastUpdated time.Time
}

const (
	MAX_TOKENS  = 20
	REFILL_RATE = 0.33
)

var ErrRateLimitExceeded = errors.New("rate limit exceeded; try again later")

func RateLimiter(identifier string) (bool, error) {
	userLock := getUserLock(identifier)
	userLock.Lock()
	defer userLock.Unlock()

	token, lastUpdated, err := GetUser(identifier)

	if errors.Is(err, redis.Nil) {
		// First request from this user/IP
		token = MAX_TOKENS
		lastUpdated = time.Now().UnixNano()
	} else if err != nil {
		return false, err
	}

	// Refill tokens if this is an existing bucket
	if lastUpdated != 0 {
		elapsed := time.Since(
			time.Unix(0, lastUpdated),
		).Seconds()

		token += elapsed * REFILL_RATE

		if token > MAX_TOKENS {
			token = MAX_TOKENS
		}
	}

	if token < 1 {
		if err := UpdateUserToken(identifier, token); err != nil {
			return false, err
		}

		return false, ErrRateLimitExceeded
	}

	token--

	if err := UpdateUserToken(identifier, token); err != nil {
		return false, err
	}

	return true, nil
}
