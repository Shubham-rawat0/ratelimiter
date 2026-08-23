package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/Shubham-rawat0/ratelimiter/limiter"
	"github.com/Shubham-rawat0/ratelimiter/utils"
)

func Middleware(next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authToken := r.Header.Get("Authorization")

		if authToken == "" {
			utils.RespondWithError(
				w,
				errors.New("no auth token"),
				http.StatusUnauthorized,
			)
			return
		}

		token := strings.Fields(authToken)

		if len(token) != 2 || token[0] != "Bearer" || token[1] == "" {
			utils.RespondWithError(
				w,
				errors.New("malformed auth token"),
				http.StatusUnauthorized,
			)
			return
		}

		userID, err := utils.VerifyToken(token[1])
		if err != nil {
			utils.RespondWithError(
				w,
				err,
				http.StatusUnauthorized,
			)
			return
		}

		ctx := context.WithValue(r.Context(), utils.UserIDContextKey{}, userID)

		r = r.WithContext(ctx)

		rateLimit(next, func(*http.Request) (string, error) {
			return userID.String(), nil
		})(w, r)
	})
}

func ipLimiter(next http.Handler) http.HandlerFunc {
	return rateLimit(next, func(r *http.Request) (string, error) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return "", errors.New("couldn't obtain client IP")
		}
		return ip, nil
	})
}

func rateLimit(next http.Handler, identifier func(*http.Request) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, err := identifier(r)
		if err != nil {
			utils.RespondWithError(w, err, http.StatusInternalServerError)
			return
		}

		available, err := limiter.RateLimiter(key)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, limiter.ErrRateLimitExceeded) {
				status = http.StatusTooManyRequests
			}
			utils.RespondWithError(w, err, status)
			return
		}
		if !available {
			utils.RespondWithError(w, limiter.ErrRateLimitExceeded, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	}
}
