package seeders

import (
	"gin-hris/models"
)

type EmployeeSeeder struct{}

func (s EmployeeSeeder) Name() string {
	return "EmployeeSeeder"
}

func (s EmployeeSeeder) Seed() error {
	var hr models.Department
	var it models.Department
	var fin models.Department
	var mkt models.Department

	if err := db.First(&hr, "code = ?", "HR").Error; err != nil {
		return err
	}
	if err := db.First(&it, "code = ?", "IT").Error; err != nil {
		return err
	}
	if err := db.First(&fin, "code = ?", "FIN").Error; err != nil {
		return err
	}
	if err := db.First(&mkt, "code = ?", "MKT").Error; err != nil {
		return err
	}

	var developer models.Position
	var manager models.Position
	var accountant models.Position
	var marketer models.Position

	if err := db.First(&developer, "title = ?", "Software Developer").Error; err != nil {
		return err
	}
	if err := db.First(&manager, "title = ?", "HR Manager").Error; err != nil {
		return err
	}
	if err := db.First(&accountant, "title = ?", "Accountant").Error; err != nil {
		return err
	}
	if err := db.First(&marketer, "title = ?", "Marketing Specialist").Error; err != nil {
		return err
	}

	hrID := uint(hr.ID)
	itID := uint(it.ID)
	finID := uint(fin.ID)
	mktID := uint(mkt.ID)
	managerID := uint(manager.ID)
	developerID := uint(developer.ID)
	accountantID := uint(accountant.ID)
	marketerID := uint(marketer.ID)

	employees := []models.Employee{
		{NIK: "10001", FullName: "Alice Johnson", Email: "alice.johnson@example.com", Status: "ACTIVE", DepartmentID: &hrID, PositionID: &managerID},
		{NIK: "10002", FullName: "Bob Williams", Email: "bob.williams@example.com", Status: "ACTIVE", DepartmentID: &itID, PositionID: &developerID},
		{NIK: "10003", FullName: "Carol Smith", Email: "carol.smith@example.com", Status: "ACTIVE", DepartmentID: &finID, PositionID: &accountantID},
		{NIK: "10004", FullName: "Dave Kim", Email: "dave.kim@example.com", Status: "ACTIVE", DepartmentID: &mktID, PositionID: &marketerID},
		{NIK: "10005", FullName: "Eve Martinez", Email: "eve.martinez@example.com", Status: "ON_LEAVE", DepartmentID: &hrID, PositionID: &managerID},
	}

	for _, employee := range employees {
		if err := db.FirstOrCreate(&employee, models.Employee{NIK: employee.NIK}).Error; err != nil {
			return err
		}
	}

	return nil
}
