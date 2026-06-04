package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type repository interface {
	Create(ctx context.Context, usr *User) error
	GetByExternalID(ctx context.Context, id uuid.UUID) (*User, error)
}

type Controller struct {
	repo repository
}

func NewController(repo repository) *Controller {
	return &Controller{repo: repo}
}

func (controller *Controller) RegisterRoutes(router *gin.Engine) {
	router.POST("/save", controller.Save)
	router.GET("/:id", controller.Get)
}

func (controller *Controller) Save(ginCtx *gin.Context) {
	var req SaveRequest
	if err := ginCtx.ShouldBindJSON(&req); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ExternalID == uuid.Nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "external_id is required and must be a valid uuid"})
		return
	}

	usr := &User{
		ExternalID:  req.ExternalID,
		Name:        req.Name,
		Email:       req.Email,
		DateOfBirth: *req.DateOfBirth,
	}
	if err := controller.repo.Create(ginCtx.Request.Context(), usr); err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ginCtx.JSON(http.StatusCreated, newResponse(usr))
}

func (controller *Controller) Get(ginCtx *gin.Context) {
	id, err := uuid.Parse(ginCtx.Param("id"))
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "id must be a valid uuid"})
		return
	}
	usr, err := controller.repo.GetByExternalID(ginCtx.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ginCtx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ginCtx.JSON(http.StatusOK, newResponse(usr))
}
