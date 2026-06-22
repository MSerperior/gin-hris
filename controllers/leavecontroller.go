package controllers

import (
	"net/http"

	"gin-hris/config"
	"gin-hris/models"

	"github.com/gin-gonic/gin"
)

type LeaveController struct{}

type leaveInput struct {
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Reason     string `json:"reason"`
	EmployeeID *uint  `json:"employee_id"`
}

func NewLeaveController() *LeaveController {
	return &LeaveController{}
}

func (c *LeaveController) Create(ctx *gin.Context) {
	var input leaveInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.EmployeeID == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "employee_id is required"})
		return
	}

	if !models.ExistsEmployee(config.DB, *input.EmployeeID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "employee not found"})
		return
	}

	leave := models.Leave{
		StartDate:  input.StartDate,
		EndDate:    input.EndDate,
		Reason:     input.Reason,
		Status:     "PENDING",
		EmployeeID: input.EmployeeID,
	}

	if err := models.CreateLeave(config.DB, &leave); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, leave)
}

func (c *LeaveController) Approve(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	leave, err := models.ApproveLeave(config.DB, id)
	if err != nil {
		handleDBError(ctx, err, "leave")
		return
	}

	ctx.JSON(http.StatusOK, leave)
}
