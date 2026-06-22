package controllers

import (
	"net/http"

	"gin-hris/config"
	"gin-hris/models"
	"github.com/gin-gonic/gin"
)

type DepartmentController struct{}

func NewDepartmentController() *DepartmentController {
	return &DepartmentController{}
}

func (c *DepartmentController) List(ctx *gin.Context) {
	departments, err := models.GetAllDepartments(config.DB)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, departments)
}

func (c *DepartmentController) Create(ctx *gin.Context) {
	var department models.Department
	if err := ctx.ShouldBindJSON(&department); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := models.CreateDepartment(config.DB, &department); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, department)
}

func (c *DepartmentController) Update(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	department, err := models.GetDepartmentByID(config.DB, uint64(id))
	if err != nil {
		handleDBError(ctx, err, "department")
		return
	}

	var input models.Department
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	department.Name = input.Name
	department.Code = input.Code

	if err := models.UpdateDepartment(config.DB, department); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, department)
}

func (c *DepartmentController) Delete(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	if err := models.DeleteDepartment(config.DB, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
