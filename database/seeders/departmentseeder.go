package seeders

import (
	"gin-hris/models"
)

type DepartmentSeeder struct{}

func (s DepartmentSeeder) Name() string {
	return "DepartmentSeeder"
}

func (s DepartmentSeeder) Seed() error {
	departments := []models.Department{
		{Name: "Human Resources", Code: "HR"},
		{Name: "Information Technology", Code: "IT"},
		{Name: "Finance", Code: "FIN"},
		{Name: "Marketing", Code: "MKT"},
	}

	// FirstOrCreate or Create depending on your preference to prevent duplicates
	for _, department := range departments {
		if err := db.FirstOrCreate(&department,
			models.Department{Code: department.Code}).Error; err != nil {
			return err
		}
	}
	return nil
}
