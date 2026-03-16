package middleware

import (
	"context"
	"fmt"
	"os"
	"strings"

	"go-fiber-clean/internal/model"
	"go-fiber-clean/pkg/exceptions"
	"go-fiber-clean/pkg/jwtutils"
	"go-fiber-clean/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// Authorize — middleware JWT untuk route protected
func Authorize(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return response.Error(c, exceptions.NewUnauthenticatedError("Authorization header is missing"))
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return response.Error(c, exceptions.NewUnauthenticatedError("Invalid authorization format"))
	}

	tokenString := parts[1]
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = os.Getenv("OAUTH2_SECRET")
	}
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}

	claims, err := jwtutils.ValidateToken(tokenString, secret)
	if err != nil {
		return response.Error(c, exceptions.NewUnauthenticatedError(err.Error()))
	}

	userClaims := model.JWTClaim{}
	if val, ok := claims["sub"].(string); ok {
		userClaims.UserID = val
	} else if val, ok := claims["sub"].(float64); ok {
		userClaims.UserID = fmt.Sprintf("%.0f", val)
	}
	if val, ok := claims["role"].(string); ok {
		userClaims.Role = val
	} else if val, ok := claims["role"].(float64); ok {
		userClaims.Role = fmt.Sprintf("%.0f", val)
	}

	c.Locals("VAR_AUTH", userClaims)
	ctx := context.WithValue(c.UserContext(), "VAR_AUTH", userClaims)
	c.SetUserContext(ctx)

	return c.Next()
}
