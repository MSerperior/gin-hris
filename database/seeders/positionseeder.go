package seeders

import (
	"gin-hris/models"
)

type PositionSeeder struct{}

func (s PositionSeeder) Name() string {
	return "PositionSeeder"
}

func (s PositionSeeder) Seed() error {
	positions := []models.Position{
		{Title: "HR Manager", BaseSalary: 12000000},
		{Title: "Software Developer", BaseSalary: 15000000},
		{Title: "Accountant", BaseSalary: 11000000},
		{Title: "Marketing Specialist", BaseSalary: 10500000},
	}

	for _, position := range positions {
		if err := db.FirstOrCreate(&position, models.Position{Title: position.Title}).Error; err != nil {
			return err
		}
	}

	return nil
}
