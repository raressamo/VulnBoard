package accounts

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type tokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

func (t *tokenIssuer) issue(userID int64) (string, error) {
	now := time.Now()
	var claims jwt.RegisteredClaims
	claims.Subject = strconv.FormatInt(userID, 10)
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(t.ttl))

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return token, nil
}

func (t *tokenIssuer) verify(token string) (int64, error) {
	var claims jwt.RegisteredClaims
	key := func(*jwt.Token) (any, error) { return t.secret, nil }
	methods := jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()})
	if _, err := jwt.ParseWithClaims(token, &claims, key, methods, jwt.WithExpirationRequired()); err != nil {
		return 0, fmt.Errorf("verify token: %w", err)
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read token subject: %w", err)
	}
	return userID, nil
}
