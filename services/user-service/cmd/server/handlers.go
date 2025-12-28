package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/user-service/internal/config"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var users = map[string]string{} // email -> hashed password

func setupRouter(cfg internalConfig.Config, log *logger.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "user-service", "status": "ok"})
	})

	r.POST("/auth/register", registerHandler(log))
	r.POST("/auth/login", loginHandler(cfg, log))
	r.GET("/auth/me", authMiddleware(cfg.JWT.Secret), meHandler)

	return r
}

func registerHandler(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=8"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if _, exists := users[req.Email]; exists {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		users[req.Email] = string(hashedPassword)
		log.Info("User registered", zap.String("email", req.Email))
		c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
	}
}

func loginHandler(cfg internalConfig.Config, log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		hashedPassword, exists := users[req.Email]
		if !exists || bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"email": req.Email, "exp": time.Now().Add(time.Duration(cfg.JWT.ExpiryHours) * time.Hour).Unix(),
		})
		tokenString, _ := token.SignedString([]byte(cfg.JWT.Secret))
		log.Info("User logged in", zap.String("email", req.Email))
		c.JSON(http.StatusOK, gin.H{"token": tokenString, "expires_in": fmt.Sprintf("%dh", cfg.JWT.ExpiryHours)})
	}
}

func meHandler(c *gin.Context) {
	email, _ := c.Get("email")
	c.JSON(http.StatusOK, gin.H{"email": email})
}

func authMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		c.Set("email", claims["email"])
		c.Next()
	}
}
