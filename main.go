package main

import (
	"gin-hris/database/migration"
	"gin-hris/database/seeders"
	"gin-hris/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	migration.Migrate()

	registry := seeders.NewSeedRegistry()
	registry.Register(seeders.DepartmentSeeder{})
	registry.Register(seeders.PositionSeeder{})
	registry.Register(seeders.EmployeeSeeder{})
	registry.Register(seeders.AttendanceSeeder{})
	registry.Register(seeders.LeaveSeeder{})
	registry.Register(seeders.SalarySeeder{})
	registry.RunAll()

	r := gin.Default()

	routes.RegisterRoutes(r)

	r.Run(":8080")
}
