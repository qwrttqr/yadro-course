package aaa

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const adminRole = "superuser" // token subject

// AAA Authentication, Authorization, Accounting
type AAA struct {
	users     map[string]string
	secretKey []byte
	tokenTTL  time.Duration
	log       *slog.Logger
}

func New(tokenTTL time.Duration, log *slog.Logger) (AAA, error) {
	const adminUser = "ADMIN_USER"
	const adminPass = "ADMIN_PASSWORD"
	const secretKey = "JWT_SECRET"
	user, ok := os.LookupEnv(adminUser)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin user from environment")
	}
	password, ok := os.LookupEnv(adminPass)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin password from environment")
	}
	secret, ok := os.LookupEnv(secretKey)
	if !ok || secret == "" {
		return AAA{}, fmt.Errorf("could not get JWT secret key from environment")
	}

	return AAA{
		users:     map[string]string{user: password},
		tokenTTL:  tokenTTL,
		secretKey: []byte(secret),
		log:       log,
	}, nil
}

func (a AAA) Login(name, password string) (string, error) {
	storedPass, exists := a.users[name]
	if !exists {
		return "", fmt.Errorf("user not found: %s", name)
	}

	if storedPass != password {
		return "", fmt.Errorf("password for user incorrect")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   adminRole,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.tokenTTL)),
	})

	tokenString, err := token.SignedString(a.secretKey)
	if err != nil {
		a.log.Error("error generating JWT", "error", err)
		return "", fmt.Errorf("error generating JWT token: %w", err)
	}
	return tokenString, nil
}

func (a AAA) Verify(tokenString string) error {
	_, err := jwt.Parse(tokenString, func(_ *jwt.Token) (any, error) {
		return a.secretKey, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithSubject(adminRole),
	)
	if err != nil {
		a.log.Error("invalid JWT", "error", err)
		return fmt.Errorf("invalid JWT: %w", err)
	}
	return nil
}
