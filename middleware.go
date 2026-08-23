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

		token := strings.Split(authToken, " ")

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

		ctx := context.WithValue(r.Context(), "userId", userID)

		r = r.WithContext(ctx)

		avail, err := limiter.RateLimiter(userID.String())
		if !avail {
			status := http.StatusInternalServerError
			if errors.Is(err, limiter.ErrRateLimitExceeded) {
				status = http.StatusTooManyRequests
			} else if err == nil {
				err = errors.New("rate limiter unavailable")
			}
			utils.RespondWithError(w, err, status)
			return
		}

		next.ServeHTTP(w, r)
	})
}


func ipLimiter(next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			utils.RespondWithError(
				w,
				errors.New("couldn't obtain ip"),
				http.StatusInternalServerError,
			)
			return
		}

		avail, err := limiter.RateLimiter(ip)

		if err != nil {
			utils.RespondWithError(
				w,
				err,
				http.StatusInternalServerError,
			)
			return
		}

		if !avail {
			utils.RespondWithError(
				w,
				limiter.ErrRateLimitExceeded,
				http.StatusTooManyRequests,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}