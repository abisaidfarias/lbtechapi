package controllers

import (
	"errors"
	"net/http"

	"github.com/abisaidfarias/lbtechapi/services"
	"github.com/gin-gonic/gin"
)

type IHomologationTestingTypeController interface {
	List() gin.HandlerFunc
	Create() gin.HandlerFunc
}

type homologationTestingTypeController struct {
	service services.IHomologationTestingTypeService
}

func NewHomologationTestingTypeController(service services.IHomologationTestingTypeService) IHomologationTestingTypeController {
	return &homologationTestingTypeController{service: service}
}

type homologationTestingTypeCreate struct {
	Name string `json:"name"`
}

// List godoc
// @Summary Homologation testing types
// @Description Editable Testing Type catalog, in order. Seeded with the default values the first time it is read.
// @Tags Homologations
// @Produce json
// @Security Bearer
// @Success 200 {array} models.HomologationTestingType
// @Router /homologation-testing-types [get]
func (c *homologationTestingTypeController) List() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		items, err := c.service.List()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, items)
	}
}

// Create godoc
// @Summary Add a homologation testing type
// @Description Internal users only. Added at the end. Unique (case-insensitive).
// @Tags Homologations
// @Accept json
// @Produce json
// @Security Bearer
// @Param value body homologationTestingTypeCreate true "name"
// @Success 201 {object} models.HomologationTestingType
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /homologation-testing-types [post]
func (c *homologationTestingTypeController) Create() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var body homologationTestingTypeCreate
		if err := ctx.ShouldBindJSON(&body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		userID := ctx.MustGet("userID").(string)
		item, err := c.service.Create(body.Name, userID)
		switch {
		case err == nil:
			ctx.JSON(http.StatusCreated, item)
		case errors.Is(err, services.ErrTestingTypeEmpty), errors.Is(err, services.ErrTestingTypeTooLong):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, services.ErrTestingTypeInternal):
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, services.ErrTestingTypeExists):
			ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
	}
}
