package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Controller struct {
	repo *Repository
}

func NewController(repo *Repository) *Controller {
	return &Controller{repo: repo}
}

func (c *Controller) Save(gc *gin.Context) {
	var req SaveRequest
	if err := gc.ShouldBindJSON(&req); err != nil {
		gc.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ExternalID != uuid.Nil {
		gc.JSON(http.StatusBadRequest, gin.H{"error": "external_id is server-generated and must not be provided"})
		return
	}

	u := &User{
		ExternalID:  uuid.New(),
		Name:        req.Name,
		Email:       req.Email,
		DateOfBirth: *req.DateOfBirth,
	}
	if err := c.repo.Create(gc.Request.Context(), u); err != nil {
		gc.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	gc.JSON(http.StatusCreated, newResponse(u))
}

func (c *Controller) Get(gc *gin.Context) {
	id, err := uuid.Parse(gc.Param("id"))
	if err != nil {
		gc.JSON(http.StatusBadRequest, gin.H{"error": "id must be a valid uuid"})
		return
	}
	u, err := c.repo.GetByExternalID(gc.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			gc.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		gc.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	gc.JSON(http.StatusOK, newResponse(u))
}
