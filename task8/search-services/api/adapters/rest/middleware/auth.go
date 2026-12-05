package middleware

import (
	"net/http"
	"strings"
)

type TokenVerifier interface {
	Verify(token string) error
}

func Auth(next http.HandlerFunc, verifier TokenVerifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Token ")
		if !ok || token == "" {
			http.Error(w, "access denied", http.StatusUnauthorized)
			return
		}
		err := verifier.Verify(token)
		if err != nil {
			http.Error(w, "access denied", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}
