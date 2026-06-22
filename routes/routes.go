package routes

import (
	"gin-hris/controllers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all API routes for the application.
func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	departmentCtrl := controllers.NewDepartmentController()
	positionCtrl := controllers.NewPositionController()
	employeeCtrl := controllers.NewEmployeeController()
	attendanceCtrl := controllers.NewAttendanceController()
	leaveCtrl := controllers.NewLeaveController()
	salaryCtrl := controllers.NewSalaryController()

	// Departments
	api.POST("/departments", departmentCtrl.Create)
	api.GET("/departments", departmentCtrl.List)
	api.PUT("/departments/:id", departmentCtrl.Update)
	api.DELETE("/departments/:id", departmentCtrl.Delete)

	// Positions
	api.POST("/positions", positionCtrl.Create)
	api.GET("/positions", positionCtrl.List)
	api.PUT("/positions/:id", positionCtrl.Update)
	api.DELETE("/positions/:id", positionCtrl.Delete)

	// Employees
	api.POST("/employees", employeeCtrl.Create)
	api.GET("/employees", employeeCtrl.List)
	api.PUT("/employees/:id", employeeCtrl.Update)

	// Attendances
	api.POST("/attendances", attendanceCtrl.Create)

	// Leaves
	api.POST("/leaves", leaveCtrl.Create)
	api.PATCH("/leaves/:id/approve", leaveCtrl.Approve)

	// Payroll / Salaries
	api.POST("/salaries/calculate", salaryCtrl.Calculate)
	api.GET("/salaries/period/:period", salaryCtrl.ListByPeriod)
}
