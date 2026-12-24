package middlewares

import (
	"strings"

	"cinelog-api/config"
	"cinelog-api/database"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// Protected rejects requests without a valid Bearer token and stores user_id for the handlers.
func Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: missing or malformed Bearer token",
			})
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Only HMAC-signed tokens are accepted.
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Unexpected signing method")
			}
			return config.JWTSecret(), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: token is invalid or expired",
			})
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// A token outlives a password change or a deleted account unless its
			// version still matches the one stored for the user.
			userID, _ := claims["user_id"].(float64)
			version, _ := claims["ver"].(float64)
			var current struct{ TokenVersion int }
			err := database.DB.Table("users").Select("token_version").Where("id = ?", uint(userID)).Take(&current).Error
			if err != nil || current.TokenVersion != int(version) {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Unauthorized: session has ended, sign in again",
				})
			}
			c.Locals("user_id", claims["user_id"])
			return c.Next()
		}

		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
}
