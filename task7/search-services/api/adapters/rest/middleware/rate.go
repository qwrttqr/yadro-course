package middleware

import (
	"net/http"

	"go.uber.org/ratelimit"
)

func Rate(next http.HandlerFunc, rps int) http.HandlerFunc {
	rl := ratelimit.New(rps)
	return func(w http.ResponseWriter, r *http.Request) {
		rl.Take()
		next.ServeHTTP(w, r)
	}
}
