package utils

import (
	"testing"

	"github.com/golang-jwt/jwt"
)

// Access token 48 soat, refresh token 30 kun (720 soat) yashaydi.
func TestGenerateTokenLifespan(t *testing.T) {
	t.Setenv("API_SECRET", "test-secret")

	access, refresh, err := GenerateToken("5", "+998901234567")
	if err != nil {
		t.Fatal(err)
	}

	check := func(name, tokenString string, hours int64) {
		claims := jwt.MapClaims{}
		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			return []byte("test-secret"), nil
		})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		lifespan := int64(claims["exp"].(float64)) - int64(claims["iat"].(float64))
		if lifespan != hours*3600 {
			t.Fatalf("%s: lifespan %d s, want %d h", name, lifespan, hours)
		}
	}

	check("access", access, 48)
	check("refresh", refresh, 720)
}
