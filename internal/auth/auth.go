package auth

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

var Parser = jwt.NewParser(
	jwt.WithValidMethods([]string{"HS256"}),
	jwt.WithExpirationRequired(),
)

func Authenticate(tokenStr string, secret []byte) (string, error) {
	if tokenStr == "" {
		return "", errors.New("missing token string")
	}

	token, err := Parser.Parse(
		tokenStr,
		func(t *jwt.Token) (any, error) {
			return secret, nil
		},
	)
	if err != nil || !token.Valid {
		return "", fmt.Errorf("error parsing token: %w", err)
	}

	userID, err := token.Claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("error reading token subject: %w", err)
	}
	if userID == "" {
		return "", errors.New("token missing subject claim")
	}

	return userID, nil
}
