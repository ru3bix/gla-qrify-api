package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/libkush/gla-qrify-api/models"
)

type AttendeeClaims struct {
	FullName        string `json:"full_name"`
	HasDanceAccess  bool   `json:"has_dance_access"`
	HasDinnerAccess bool   `json:"has_dinner_access"`
	jwt.RegisteredClaims
}

func GenerateJWT(attendee models.Attendee, duration time.Duration) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", errors.New("JWT secret is not set")
	}
	claims := &AttendeeClaims{
		FullName:        attendee.FullName,
		HasDanceAccess:  attendee.HasDanceAccess,
		HasDinnerAccess: attendee.HasDinnerAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   attendee.ID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			Issuer:    "kush",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func ValidateJWT(tokenString string) (*AttendeeClaims, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT secret is not set")
	}
	token, err := jwt.ParseWithClaims(tokenString, &AttendeeClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*AttendeeClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, err
	}
}
