package migration

import (
	"gin-hris/config"
	"gin-hris/models"
)

func Migrate() {
	db := config.ConnectDB()
	// Migrate the schema
	db.AutoMigrate(&models.Department{})
	db.AutoMigrate(&models.Position{})
	db.AutoMigrate(&models.Employee{})
	db.AutoMigrate(&models.Attendance{})
	db.AutoMigrate(&models.Leave{})
	db.AutoMigrate(&models.Salary{})
}
