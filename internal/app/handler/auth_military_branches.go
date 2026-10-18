package handler

import (
	"army/internal/app/ds"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type RegisterUserRequest struct {
	Login    string `json:"login" example:"anna_new"`
	Password string `json:"password" example:"Password123"`
}
type LoginRequest struct {
	Login    string `json:"login" example:"anna_lab4"`
	Password string `json:"password" example:"Lab4Test2026!"`
}

func jwtSecret() []byte {
	return []byte(os.Getenv("JWT_SECRET"))
}

func createToken(userID int64) (string, error) {
	secret := jwtSecret()
	if len(secret) == 0 {
		return "", errors.New("JWT_SECRET не задан")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// RegisterUserAPI godoc
// @Summary Регистрация пользователя
// @Description Создаёт пользователя с уникальным логином и паролем не короче 8 символов.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterUserRequest true "Данные регистрации"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /api/users [post]
func (h *Handler) RegisterUserAPI(c *gin.Context) {
	var request struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&request); err != nil ||
		strings.TrimSpace(request.Login) == "" ||
		len(request.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "fail",
			"message": "Укажите логин и пароль длиной не менее 8 символов",
		})
		return
	}

	request.Login = strings.TrimSpace(request.Login)

	_, err := h.repository.GetUserByLogin(request.Login)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"status":  "fail",
			"message": "Этот логин уже занят",
		})
		return
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "fail",
			"message": "Не удалось проверить логин",
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "fail",
			"message": "Не удалось обработать пароль",
		})
		return
	}

	user := &ds.User{
		Login:    request.Login,
		Password: string(passwordHash),
	}

	if err := h.repository.CreateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "fail",
			"message": "Не удалось создать пользователя",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data": gin.H{
			"id":    user.ID,
			"login": user.Login,
		},
	})
}

// AuthAPI godoc
// @Summary Вход пользователя
// @Description Проверяет логин и пароль и возвращает JWT-токен.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Данные для входа"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/login [post]
func (h *Handler) AuthAPI(c *gin.Context) {
	var request struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "fail",
			"message": "Некорректные данные",
		})
		return
	}

	user, err := h.repository.GetUserByLogin(strings.TrimSpace(request.Login))
	if err != nil || bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "fail",
			"message": "Неверный логин или пароль",
		})
		return
	}

	token, err := createToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "fail",
			"message": "Не удалось создать токен. Проверьте JWT_SECRET",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":    user.ID,
				"login": user.Login,
			},
		},
	})
}

func AuthMiddleware() gin.HandlerFunc {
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

		c.Next()
	}
}
