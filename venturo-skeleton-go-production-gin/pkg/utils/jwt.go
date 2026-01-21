package utils

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID uuid.UUID, email string, secret string, expireHours int) (string, error) {
	jti := uuid.New().String()
	claims := JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(expireHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateJWT(tokenString string, secret string) (*JWTClaims, error) {
	// Algorithm whitelist - only allow HS256
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		// Validate the signing algorithm
		if alg, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || alg.Alg() != "HS256" {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}

// ValidateJWTWithRotation validates JWT with support for secret rotation
func ValidateJWTWithRotation(tokenString string, currentSecret string, rotationSecret string) (*JWTClaims, error) {
	// Try current secret first
	claims, err := ValidateJWT(tokenString, currentSecret)
	if err == nil {
		return claims, nil
	}

	// If rotation secret is available, try it as fallback
	if rotationSecret != "" {
		claims, err = ValidateJWT(tokenString, rotationSecret)
		if err == nil {
			return claims, nil
		}
	}

	return nil, fmt.Errorf("token validation failed with both secrets")
}

func ToJSON(data interface{}) (string, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}
