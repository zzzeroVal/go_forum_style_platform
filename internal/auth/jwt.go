package auth

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTGenerator struct {
	signingKey string
}

func NewJWTGenerator(key string) *JWTGenerator {
	generator := &JWTGenerator{signingKey: key}
	return generator
}

func (j *JWTGenerator) GetUserToken(userID int) (string, error) {
	expiresAt := time.Now().Add(time.Minute * 15)
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	userToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return userToken.SignedString([]byte(j.signingKey))
}
