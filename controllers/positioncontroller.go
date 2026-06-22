package controllers

import (
	"net/http"

	"gin-hris/config"
	"gin-hris/models"

	"github.com/gin-gonic/gin"
)

type PositionController struct{}

func NewPositionController() *PositionController {
	return &PositionController{}
}

func (c *PositionController) List(ctx *gin.Context) {
	positions, err := models.GetAllPositions(config.DB)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, positions)
}

func (c *PositionController) Create(ctx *gin.Context) {
	var position models.Position
	if err := ctx.ShouldBindJSON(&position); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := models.CreatePosition(config.DB, &position); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, position)
}

func (c *PositionController) Update(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	position, err := models.GetPositionByID(config.DB, uint64(id))
	if err != nil {
		handleDBError(ctx, err, "position")
		return
	}

	var input models.Position
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	position.Title = input.Title
	position.BaseSalary = input.BaseSalary

	if err := models.UpdatePosition(config.DB, position); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, position)
}

func (c *PositionController) Delete(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	if err := models.DeletePosition(config.DB, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
