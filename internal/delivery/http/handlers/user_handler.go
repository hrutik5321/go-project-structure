package handlers

import (
	"context"
	"errors"
	"net/http"

	"folderstructure-go/internal/usecase"
	"folderstructure-go/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	userUC   usecase.UserUsecase
	validate *validator.Validate
}

type createUserRequest struct {
	Name  string `json:"name" validate:"required,min=2,max=120"`
	Email string `json:"email" validate:"required,email"`
}

func NewUserHandler(userUC usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUC:   userUC,
		validate: validator.New(),
	}
}

// CreateUser godoc
// @Summary Create user
// @Description Create a user resource
// @Tags Users
// @Accept json
// @Produce json
// @Param request body createUserRequest true "user payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.WriteError(c, http.StatusBadRequest, "INVALID_JSON", "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		utils.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	user, err := h.userUC.Create(c.Request.Context(), usecase.CreateUserInput{Name: req.Name, Email: req.Email})
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidInput):
			utils.WriteError(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			utils.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "could not create user")
		}
		return
	}

	utils.WriteSuccess(c, http.StatusCreated, user)
}

// GetUser godoc
// @Summary Get user by ID
// @Description Fetch a user resource by id
// @Tags Users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userUC.GetByID(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidInput):
			utils.WriteError(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		case errors.Is(err, usecase.ErrNotFound):
			utils.WriteError(c, http.StatusNotFound, "NOT_FOUND", "user not found")
		default:
			utils.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "could not get user")
		}
		return
	}

	utils.WriteSuccess(c, http.StatusOK, user)
}

type HealthHandler struct {
	pingFn func(context.Context) error
}

func NewHealthHandler(pingFn func(context.Context) error) *HealthHandler {
	return &HealthHandler{pingFn: pingFn}
}

// Health godoc
// @Summary Health check
// @Description Service and database health status
// @Tags Health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 503 {object} map[string]interface{}
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	if err := h.pingFn(c.Request.Context()); err != nil {
		utils.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database unavailable")
		return
	}
	utils.WriteSuccess(c, http.StatusOK, gin.H{"status": "ok"})
}
