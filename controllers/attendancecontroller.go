package controllers

import (
	"net/http"
	"strings"

	"gin-hris/config"
	"gin-hris/models"

	"github.com/gin-gonic/gin"
)

type AttendanceController struct{}

type attendanceInput struct {
	Date       string `json:"date"`
	CheckIn    string `json:"check_in"`
	CheckOut   string `json:"check_out"`
	Status     string `json:"status"`
	EmployeeID *uint  `json:"employee_id"`
}

func NewAttendanceController() *AttendanceController {
	return &AttendanceController{}
}

func (c *AttendanceController) Create(ctx *gin.Context) {
	var input attendanceInput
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

	checkIn, err := parseTimeField(input.CheckIn)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid check_in format"})
		return
	}

	checkOut, err := parseTimeField(input.CheckOut)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid check_out format"})
		return
	}

	attendance := models.Attendance{
		Date:       input.Date,
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		Status:     strings.ToUpper(strings.TrimSpace(input.Status)),
		EmployeeID: input.EmployeeID,
	}

	if attendance.Status == "" {
		attendance.Status = "PRESENT"
	}

	if err := models.CreateAttendance(config.DB, &attendance); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, attendance)
}
