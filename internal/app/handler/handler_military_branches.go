package handler

import (
	"army/internal/app/ds"
	"army/internal/app/repository"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repository repository.MilitaryBranchRepository
}

func New(repo repository.MilitaryBranchRepository) *Handler {
	return &Handler{
		repository: repo,
	}
}
func (h *Handler) GetMilitaryBranches(c *gin.Context) {
	speedText := c.Query("speed")

	var militaryBranches []ds.MilitaryBranch
	var err error

	if speedText == "" {
		militaryBranches, err = h.repository.GetMilitaryBranches()
	} else {
		speed, parseErr := strconv.Atoi(speedText)

		if parseErr != nil {
			c.HTML(400, "military_branch.html", gin.H{
				"error": "Неверное значение скорости",
			})
			return
		}

		militaryBranches, err = h.repository.GetMilitaryBranchesBySpeed(speed)
	}

	if err != nil {
		c.HTML(500, "military_branch.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	type MilitaryBranchView struct {
		MilitaryBranch ds.MilitaryBranch
		LikesCount     int
	}

	militaryBranchesView := []MilitaryBranchView{}

	for _, militaryBranch := range militaryBranches {
		if militaryBranch.Status != "опубликован" {
			continue
		}

		likesCount, err := h.repository.GetLikesCount(militaryBranch.ID)
		if err != nil {
			c.HTML(500, "military_branch.html", gin.H{
				"error": err.Error(),
			})
			return
		}

		militaryBranchesView = append(militaryBranchesView, MilitaryBranchView{
			MilitaryBranch: militaryBranch,
			LikesCount:     likesCount,
		})
	}
	c.HTML(200, "military_branch.html", gin.H{
		"militaryBranches": militaryBranchesView,
		"speed":            speedText,
	})
}

// GetMilitaryBranchesAPI godoc
// @Summary Получить список военных веток
// @Description Возвращает список военных веток. Можно фильтровать по скорости.
// @Tags military_branches
// @Produce json
// @Param speed query integer false "Скорость передвижения"
// @Success 200 {array} MilitaryBranchSerializer
// @Failure 400 {object} map[string]interface{} "Неверное значение скорости"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /api/military_branches [get]
func (h *Handler) GetMilitaryBranchesAPI(c *gin.Context) {
	speedText := c.Query("speed")

	var militaryBranches []ds.MilitaryBranch
	var err error

	if speedText == "" {
		militaryBranches, err = h.repository.GetMilitaryBranches()
	} else {
		speed, parseErr := strconv.Atoi(speedText)

		if parseErr != nil {
			c.JSON(400, gin.H{
				"error": "Неверное значение скорости",
			})
			return
		}

		militaryBranches, err = h.repository.GetMilitaryBranchesBySpeed(speed)
	}

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	result := make([]MilitaryBranchSerializer, 0, len(militaryBranches))

	for _, militaryBranch := range militaryBranches {
		result = append(
			result,
			NewMilitaryBranchSerializer(militaryBranch),
		)
	}

	c.JSON(200, result)
}

func (h *Handler) GetMilitaryBranchesBySpeed(c *gin.Context) {
	speedText := c.Query("speed")

	if speedText == "" {
		h.GetMilitaryBranches(c)
		return
	}

	speed, err := strconv.Atoi(speedText)
	if err != nil {
		c.HTML(400, "military_branch.html", gin.H{
			"error": "Неверное значение скорости",
		})
		return
	}

	militaryBranches, err := h.repository.GetMilitaryBranchesBySpeed(speed)
	if err != nil {
		c.HTML(500, "military_branch.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	c.HTML(200, "military_branch.html", gin.H{
		"militaryBranches": militaryBranches,
	})
}

func (h *Handler) GetMilitaryBranch(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(400, "army.html", gin.H{
			"error": "Неверный идентификатор",
		})
		return
	}

	militaryBranch, err := h.repository.GetMilitaryBranch(id)
	if err != nil {
		c.HTML(404, "army.html", gin.H{
			"error": "Род войск не найден",
		})
		return
	}

	c.HTML(200, "army.html", gin.H{
		"militaryBranch": militaryBranch,
	})
}

func (h *Handler) GetArmy(c *gin.Context) {
	id := int64(1)

	idText := c.Query("id")

	if idText != "" {
		parsedID, err := strconv.ParseInt(idText, 10, 64)

		if err == nil {
			id = parsedID
		}
	}

	var militaryBranch *ds.MilitaryBranch
	var err error

	if c.Query("next") == "true" {
		militaryBranch, err = h.repository.GetNextMilitaryBranch(id)
	} else {
		militaryBranch, err = h.repository.GetMilitaryBranch(id)
	}

	if err != nil {
		c.HTML(404, "army.html", gin.H{
			"error": "Род войск не найден",
		})
		return
	}

	likesCount, err := h.repository.GetLikesCount(militaryBranch.ID)

	if err != nil {
		c.HTML(500, "army.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	militaryBranch.Terrain = "равнине"
	militaryBranch.Speed = militaryBranch.SpeedPlain

	c.HTML(200, "army.html", gin.H{
		"militaryBranch": militaryBranch,
		"likesCount":     likesCount,
	})
}

func (h *Handler) GetNewArmy(c *gin.Context) {
	draft, err := h.repository.GetMilitaryBranchDraft(ds.CurrentUserID)

	if err != nil {
		c.HTML(200, "new_army.html", gin.H{
			"hasDraft": false,
		})
		return
	}

	c.HTML(200, "new_army.html", gin.H{
		"hasDraft": true,
		"draft":    draft,
	})
}
func (h *Handler) CreateMilitaryBranch(c *gin.Context) {
	name := c.PostForm("name")

	_, err := h.repository.CreateMilitaryBranch(name, ds.CurrentUserID)
	if err != nil {
		c.HTML(500, "new_army.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Redirect(302, "/new_army")
}
func (h *Handler) PublishMilitaryBranch(c *gin.Context) {
	id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
	if err != nil {
		c.HTML(400, "new_army.html", gin.H{
			"error": "Неверный идентификатор",
		})
		return
	}

	description := c.PostForm("description")

	speedPlain, err := strconv.Atoi(c.PostForm("speed_plain"))
	if err != nil {
		c.HTML(400, "new_army.html", gin.H{
			"error": "Неверная скорость на равнине",
		})
		return
	}

	food, err := strconv.Atoi(c.PostForm("food"))
	if err != nil {
		c.HTML(400, "new_army.html", gin.H{
			"error": "Неверное значение питания",
		})
		return
	}

	err = h.repository.PublishMilitaryBranch(
		id,
		description,
		speedPlain,
		food,
	)
	if err != nil {
		c.HTML(500, "new_army.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Redirect(302, "/military_branch")
}

// PublishMilitaryBranchAPI godoc
// @Summary Опубликовать военную ветку
// @Description Публикует черновик текущего пользователя.
// @Tags military_branches
// @Accept multipart/form-data
// @Produce json
// @Param id path integer true "ID военной ветки"
// @Param description formData string false "Описание военной ветки"
// @Param speed_plain formData integer true "Скорость на равнине, км/день"
// @Param food formData integer true "Питание, кг/день"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches/{id} [put]
func (h *Handler) PublishMilitaryBranchAPI(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректный id",
		})
		return
	}

	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Некорректный ID пользователя",
		})
		return
	}

	description := c.PostForm("description")

	speedPlain, err := strconv.Atoi(c.PostForm("speed_plain"))
	if err != nil || speedPlain < 0 {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректная скорость на равнине",
		})
		return
	}

	food, err := strconv.Atoi(c.PostForm("food"))
	if err != nil || food < 0 {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректное значение питания",
		})
		return
	}

	err = h.repository.PublishMilitaryBranchForUser(
		id,
		currentUserID,
		description,
		speedPlain,
		food,
	)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "fail",
			"message": "Черновик не найден или недоступен для публикации",
		})
		return
	}

	branch, err := h.repository.GetMilitaryBranch(id)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "fail",
			"message": "Род войск не найден",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
		"data":   NewMilitaryBranchSerializer(*branch),
	})
}

func (h *Handler) DeleteMilitaryBranch(c *gin.Context) {
	id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
	if err != nil {
		c.HTML(400, "military_branch.html", gin.H{
			"error": "Неверный идентификатор",
		})
		return
	}

	err = h.repository.DeleteMilitaryBranch(id)
	if err != nil {
		c.HTML(500, "military_branch.html", gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Redirect(302, "/military_branch")
}

// DeleteMilitaryBranchAPI godoc
// @Summary Удалить военную ветку
// @Description Удаляет доступную текущему пользователю запись.
// @Tags military_branches
// @Produce json
// @Param id path integer true "ID военной ветки"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches/{id} [delete]
func (h *Handler) DeleteMilitaryBranchAPI(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректный id",
		})
		return
	}

	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Некорректный ID пользователя",
		})
		return
	}

	if err := h.repository.DeleteMilitaryBranchForUser(id, currentUserID); err != nil {
		c.JSON(404, gin.H{
			"status":  "fail",
			"message": "Запись не найдена или недоступна для удаления",
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Военная ветка удалена",
	})
}

// CreateMilitaryBranchAPI godoc
// @Summary Создать черновик военной ветки
// @Description Создаёт черновик и при необходимости загружает изображение и видео.
// @Tags military_branches
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "Название военной ветки"
// @Param image formData file false "Изображение"
// @Param video formData file false "Видео"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches [post]
func (h *Handler) CreateMilitaryBranchAPI(c *gin.Context) {
	name := c.PostForm("name")

	if name == "" {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Название рода войск обязательно",
		})
		return
	}

	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Некорректный ID пользователя",
		})
		return
	}

	branch, err := h.repository.CreateMilitaryBranch(name, currentUserID)
	if err != nil {
		c.JSON(500, gin.H{
			"status":  "fail",
			"message": err.Error(),
		})
		return
	}

	// Загрузка изображения
	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()

		fileName, err := h.repository.UploadFile(
			file,
			header.Size,
			header.Header.Get("Content-Type"),
			".jpg",
		)
		if err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}

		branch.ImageURL = fileName

		if err := h.repository.UpdateMilitaryBranchImage(branch.ID, fileName); err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}
	}

	// Загрузка видео
	videoFile, videoHeader, err := c.Request.FormFile("video")
	if err == nil {
		defer videoFile.Close()

		videoFileName, err := h.repository.UploadFile(
			videoFile,
			videoHeader.Size,
			videoHeader.Header.Get("Content-Type"),
			".mp4",
		)
		if err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}

		branch.VideoURL = videoFileName

		if err := h.repository.UpdateMilitaryBranchVideo(branch.ID, videoFileName); err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}
	}

	c.JSON(201, gin.H{
		"status": "success",
		"data":   NewMilitaryBranchSerializer(*branch),
	})
}

// GetMilitaryBranchDraftAPI godoc
// @Summary Получить свой черновик
// @Tags military_branches
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches/draft [get]
func (h *Handler) GetMilitaryBranchDraftAPI(c *gin.Context) {
	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Некорректный ID пользователя",
		})
		return
	}

	branch, err := h.repository.GetMilitaryBranchDraft(currentUserID)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "fail",
			"message": "Черновик не найден",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
		"data":   NewMilitaryBranchSerializer(*branch),
	})
}

// GetMilitaryFeedAPI godoc
// @Summary Получить ленту военных веток
// @Tags military_branches
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches/feed [get]
func (h *Handler) GetMilitaryFeedAPI(c *gin.Context) {
	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Некорректный ID пользователя",
		})
		return
	}
	fmt.Println("DEBUG: currentUserID =", currentUserID)
	branches, err := h.repository.GetMilitaryBranches()
	if err != nil {
		c.JSON(500, gin.H{
			"status":  "fail",
			"message": err.Error(),
		})
		return
	}

	result := make([]MilitaryBranchSerializer, 0, len(branches))

	for _, branch := range branches {
		item := NewMilitaryBranchSerializer(branch)

		if branch.CreatorID == currentUserID {
			item.IsCreator = 1
		} else {
			item.IsCreator = 0
		}

		liked, err := h.repository.IsLiked(currentUserID, branch.ID)
		if err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}

		item.Liked = 0
		if liked {
			item.Liked = 1
		}

		result = append(result, item)
	}

	c.JSON(200, gin.H{
		"status": "success",
		"data":   result,
	})
}

// GetMilitaryBranchAPI godoc
// @Summary Получить военную ветку по ID
// @Description Возвращает одну военную ветку. При next=true возвращает следующую.
// @Tags military_branches
// @Produce json
// @Param id path integer true "ID военной ветки"
// @Param next query boolean false "Получить следующую ветку"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/military_branches/{id} [get]
func (h *Handler) GetMilitaryBranchAPI(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректный id",
		})
		return
	}

	if c.Query("next") == "true" {
		nextBranch, err := h.repository.GetNextMilitaryBranch(id)

		if err != nil {
			c.JSON(404, gin.H{
				"status":  "fail",
				"message": "Следующий род войск не найден",
			})
			return
		}

		c.JSON(200, gin.H{
			"status": "success",
			"data":   NewMilitaryBranchSerializer(*nextBranch),
		})
		return
	}

	branch, err := h.repository.GetMilitaryBranch(id)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "fail",
			"message": "Род войск не найден",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
		"data":   NewMilitaryBranchSerializer(*branch),
	})
}

// LikeMilitaryBranchAPI godoc
// @Summary Поставить или отменить лайк
// @Description Параметр like=0 отменяет лайк.
// @Tags military_branches
// @Produce json
// @Param id path integer true "ID военной ветки"
// @Param like query integer false "0 — отменить лайк"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/military_branches/{id}/like [post]
func (h *Handler) LikeMilitaryBranchAPI(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"status":  "fail",
			"message": "Некорректный id",
		})
		return
	}

	// Получаем ID авторизованного пользователя из JWT
	userID, ok := c.Get("userID")
	if !ok {
		c.JSON(401, gin.H{
			"status":  "fail",
			"message": "Пользователь не авторизован",
		})
		return
	}

	currentUserID := userID.(int64)

	likeValue := c.Query("like")

	// like=0 — отменить лайк
	if likeValue == "0" {
		if err := h.repository.DeleteLike(currentUserID, id); err != nil {
			c.JSON(500, gin.H{
				"status":  "fail",
				"message": err.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "Лайк отменён",
		})
		return
	}

	// Поставить лайк
	like := &ds.MilitaryBranchLike{
		UserID:           currentUserID,
		MilitaryBranchID: id,
	}

	if err := h.repository.CreateLike(like); err != nil {
		c.JSON(500, gin.H{
			"status":  "fail",
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
		"data":   like,
	})
}
func (h *Handler) RegisterHandler(r *gin.Engine) {
	// Старые HTML-маршруты
	r.GET("/military_branch", h.GetMilitaryBranches)
	r.GET("/army", h.GetArmy)
	r.GET("/new_army", h.GetNewArmy)

	// Публичное API
	r.GET("/api/military_branches", h.GetMilitaryBranchesAPI)
	r.GET("/api/military_branches/:id", h.GetMilitaryBranchAPI)
	r.POST("/api/users", h.RegisterUserAPI)
	r.POST("/api/login", h.AuthAPI)

	// API, требующее авторизации
	r.GET("/api/military_branches/draft",
		AuthWithRedisMiddleware(), h.GetMilitaryBranchDraftAPI)
	r.GET("/api/military_branches/feed",
		AuthWithRedisMiddleware(), h.GetMilitaryFeedAPI)
	r.POST("/api/logout",
		AuthWithRedisMiddleware(), h.LogoutAPI)
	r.DELETE("/api/military_branches/:id",
		AuthWithRedisMiddleware(), h.DeleteMilitaryBranchAPI)
	r.POST("/api/military_branches/:id/like",
		AuthWithRedisMiddleware(), h.LikeMilitaryBranchAPI)
	r.POST("/api/military_branches",
		AuthWithRedisMiddleware(), h.CreateMilitaryBranchAPI)
	r.PUT("/api/military_branches/:id",
		AuthWithRedisMiddleware(), h.PublishMilitaryBranchAPI)

	// Старые HTML-действия
	r.POST("/new_army", h.CreateMilitaryBranch)
	r.POST("/publish_army", h.PublishMilitaryBranch)
	r.POST("/delete_army", h.DeleteMilitaryBranch)
}

func (h *Handler) RegisterStatic(r *gin.Engine) {
	r.Static("/static", "../Web_history_army_RIP_frontend_2026/resources")
	r.LoadHTMLGlob("../Web_history_army_RIP_frontend_2026/templates/*")
}
