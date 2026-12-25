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
	return &JWTGenerator{signingKey: key}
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

func (j *JWTGenerator) CheckUserToken(jwtToken string) (int, error) {
	claims := jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(jwtToken, &claims,
		func(token *jwt.Token) (any, error) {
		return []byte(j.signingKey), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return 0, err
	}
	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, err
	}
	return userID, nil
}
