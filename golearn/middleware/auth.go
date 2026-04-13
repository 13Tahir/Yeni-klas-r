package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// In a real application, use configuration or environment variables
var jwtSecretKey = []byte("golearn_super_secret_key")

// AuthRequired is a middleware that checks if the request has a valid JWT token
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		// Check bearer format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecretKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Extract claims and set them in the context
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Extract user_id as float64 (JWT standard wrapper for JSON numbers), convert to uint 
			if userIDFloat, ok := claims["user_id"].(float64); ok {
				c.Set("user_id", uint(userIDFloat))
			}
			if role, ok := claims["role"].(string); ok {
				c.Set("role", role)
			}
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Failed to extract claims from token"})
			c.Abort()
			return
		}

		// Continue down the chain
		c.Next()
	}
}

// RoleRequired restricts access based on role
func RoleRequired(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role.(string) != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access forbidden: insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// TeacherOnly is a convenience wrapper for RoleRequired("teacher")
func TeacherOnly() gin.HandlerFunc {
	return RoleRequired("teacher")
}
