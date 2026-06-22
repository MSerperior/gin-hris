package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"gin-hris/config"
	"gin-hris/models"

	"github.com/gin-gonic/gin"
)

type EmployeeController struct{}

type employeeInput struct {
	NIK          string `json:"nik"`
	FullName     string `json:"name"`
	Email        string `json:"email"`
	Status       string `json:"status"`
	PositionID   *uint  `json:"position_id"`
	DepartmentID *uint  `json:"department_id"`
}

func NewEmployeeController() *EmployeeController {
	return &EmployeeController{}
}

func (c *EmployeeController) Create(ctx *gin.Context) {
	var input employeeInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.DepartmentID == nil || input.PositionID == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "department_id and position_id are required"})
		return
	}

	if !models.ExistsDepartment(config.DB, *input.DepartmentID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "department not found"})
		return
	}

	if !models.ExistsPosition(config.DB, *input.PositionID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "position not found"})
		return
	}

	employee := models.Employee{
		NIK:          input.NIK,
		FullName:     input.FullName,
		Email:        input.Email,
		Status:       strings.ToUpper(input.Status),
		DepartmentID: input.DepartmentID,
		PositionID:   input.PositionID,
	}

	if err := models.CreateEmployee(config.DB, &employee); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	employeeWithRelations, err := models.GetEmployeeByID(config.DB, employee.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, employeeWithRelations)
}

func (c *EmployeeController) List(ctx *gin.Context) {
	filter := models.EmployeeFilter{
		Search: strings.TrimSpace(ctx.Query("search")),
		Status: strings.ToUpper(strings.TrimSpace(ctx.Query("status"))),
	}

	if departmentID := strings.TrimSpace(ctx.Query("department_id")); departmentID != "" {
		if id, err := parseUintString(departmentID); err == nil {
			filter.DepartmentID = &id
		} else {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid department_id"})
			return
		}
	}

	if positionID := strings.TrimSpace(ctx.Query("position_id")); positionID != "" {
		if id, err := parseUintString(positionID); err == nil {
			filter.PositionID = &id
		} else {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid position_id"})
			return
		}
	}

	employees, err := models.FindEmployees(config.DB, filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, employees)
}

func (c *EmployeeController) Update(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	employee, err := models.GetEmployeeByID(config.DB, uint64(id))
	if err != nil {
		handleDBError(ctx, err, "employee")
		return
	}

	var input employeeInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.DepartmentID != nil && !models.ExistsDepartment(config.DB, *input.DepartmentID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "department not found"})
		return
	}

	if input.PositionID != nil && !models.ExistsPosition(config.DB, *input.PositionID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "position not found"})
		return
	}

	if input.NIK != "" {
		employee.NIK = input.NIK
	}
	if input.FullName != "" {
		employee.FullName = input.FullName
	}
	if input.Email != "" {
		employee.Email = input.Email
	}
	if input.Status != "" {
		employee.Status = strings.ToUpper(input.Status)
	}
	if input.DepartmentID != nil {
		employee.DepartmentID = input.DepartmentID
	}
	if input.PositionID != nil {
		employee.PositionID = input.PositionID
	}

	if err := models.UpdateEmployee(config.DB, employee); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	employeeWithRelations, err := models.GetEmployeeByID(config.DB, employee.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, employeeWithRelations)
}

func parseUintString(value string) (uint, error) {
	raw := strings.TrimSpace(value)
	id, err := strconv.ParseUint(raw, 10, 32)
	return uint(id), err
}
