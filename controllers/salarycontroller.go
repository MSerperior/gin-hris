package controllers

import (
	"net/http"

	"gin-hris/config"
	"gin-hris/models"

	"github.com/gin-gonic/gin"
)

type SalaryController struct{}

type salaryCalculationRequest struct {
	Period string `json:"period" binding:"required"`
}

func NewSalaryController() *SalaryController {
	return &SalaryController{}
}

func (c *SalaryController) Calculate(ctx *gin.Context) {
	var request salaryCalculationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	periodDate, err := normalizePeriod(request.Period)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid period format; expected YYYY-MM or YYYY-MM-DD"})
		return
	}

	salaries, err := models.CalculateSalariesForPeriod(config.DB, periodDate)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, salaries)
}

func (c *SalaryController) ListByPeriod(ctx *gin.Context) {
	period := ctx.Param("period")
	periodDate, err := normalizePeriod(period)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid period format; expected YYYY-MM or YYYY-MM-DD"})
		return
	}

	salaries, err := models.GetSalariesByPeriod(config.DB, periodDate)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, salaries)
}
