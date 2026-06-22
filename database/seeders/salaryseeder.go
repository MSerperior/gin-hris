package seeders

import "gin-hris/models"

type SalarySeeder struct{}

func (s SalarySeeder) Name() string {
	return "SalarySeeder"
}

func (s SalarySeeder) Seed() error {
	var alice models.Employee
	var bob models.Employee
	var carol models.Employee

	if err := db.First(&alice, "nik = ?", "10001").Error; err != nil {
		return err
	}
	if err := db.First(&bob, "nik = ?", "10002").Error; err != nil {
		return err
	}
	if err := db.First(&carol, "nik = ?", "10003").Error; err != nil {
		return err
	}

	aliceID := uint(alice.ID)
	bobID := uint(bob.ID)
	carolID := uint(carol.ID)

	salaries := []models.Salary{
		{Period: "2026-06-01", BasicSalary: 12000000, Allowance: 300000, Deduction: 50000, NetSalary: 12250000, EmployeeID: &aliceID},
		{Period: "2026-06-01", BasicSalary: 15000000, Allowance: 300000, Deduction: 50000, NetSalary: 15250000, EmployeeID: &bobID},
		{Period: "2026-06-01", BasicSalary: 11000000, Allowance: 200000, Deduction: 50000, NetSalary: 11150000, EmployeeID: &carolID},
	}

	for _, salary := range salaries {
		if err := db.FirstOrCreate(&salary, models.Salary{Period: salary.Period, EmployeeID: salary.EmployeeID}).Error; err != nil {
			return err
		}
	}

	return nil
}
