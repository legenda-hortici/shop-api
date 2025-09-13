package jwt

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ExtractUserIDFromToken(ctx *fiber.Ctx, jwtSecret string) (int64, error) {
	authHeader := ctx.Get("Authorization")
	if authHeader == "" {
		return 0, errors.New("missing authorization header")
	}

	// Обычно токен приходит как "Bearer <token>"
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return 0, errors.New("invalid authorization header")
	}

	tokenStr := parts[1]

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Проверяем алгоритм
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	// Извлекаем claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	// user_id должен быть в токене
	userIDFloat, ok := claims["user_id"].(float64) // jwt хранит числа как float64
	if !ok {
		return 0, errors.New("user_id not found in token")
	}

	return int64(userIDFloat), nil
}
