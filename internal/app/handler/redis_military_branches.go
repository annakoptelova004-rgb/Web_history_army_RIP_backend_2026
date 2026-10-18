package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

var (
	redisOnce   sync.Once
	redisClient *redis.Client
)

func getRedisClient() *redis.Client {
	redisOnce.Do(func() {
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "localhost:6379"
		}
		redisClient = redis.NewClient(&redis.Options{Addr: addr})
	})
	return redisClient
}

func tokenRedisKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "revoked:jwt:" + hex.EncodeToString(sum[:])
}

func bearerToken(c *gin.Context) (string, bool) {
	parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") ||
		strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

func authenticateJWT(c *gin.Context, rawToken string) bool {
	secret := jwtSecret()
	if len(secret) == 0 {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"message": "JWT_SECRET не задан",
		})
		return false
	}

	token, err := jwt.Parse(
		rawToken,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("недопустимый алгоритм подписи")
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Недействительный или просроченный токен",
		})
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Некорректные данные токена",
		})
		return false
	}

	userID, ok := claims["user_id"].(float64)
	if !ok || userID <= 0 || userID != float64(int64(userID)) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Некорректный ID пользователя",
		})
		return false
	}

	c.Set("userID", int64(userID))
	return true
}

func AuthWithRedisMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, ok := bearerToken(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Требуется Bearer-токен",
			})
			return
		}

		if !authenticateJWT(c, rawToken) {
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		err := getRedisClient().Get(ctx, tokenRedisKey(rawToken)).Err()
		if err == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Токен отозван. Выполните вход повторно",
			})
			return
		}
		if err != redis.Nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "Redis временно недоступен",
			})
			return
		}

		c.Next()
	}
}

// LogoutAPI godoc
// @Summary Выход пользователя
// @Description Отзывает текущий JWT-токен через Redis.
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/logout [post]
func (h *Handler) LogoutAPI(c *gin.Context) {
	rawToken, ok := bearerToken(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Требуется Bearer-токен",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	err := getRedisClient().Set(
		ctx,
		tokenRedisKey(rawToken),
		"revoked",
		24*time.Hour,
	).Err()

	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"message": "Не удалось завершить сессию",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Сессия завершена",
	})
}
