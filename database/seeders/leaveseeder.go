package seeders

import "gin-hris/models"

type LeaveSeeder struct{}

func (s LeaveSeeder) Name() string {
	return "LeaveSeeder"
}

func (s LeaveSeeder) Seed() error {
	var eve models.Employee
	if err := db.First(&eve, "nik = ?", "10005").Error; err != nil {
		return err
	}

	eveID := uint(eve.ID)
	leave := models.Leave{
		StartDate:  "2026-06-10",
		EndDate:    "2026-06-14",
		Reason:     "Family medical leave",
		Status:     "APPROVED",
		EmployeeID: &eveID,
	}

	return db.FirstOrCreate(&leave, models.Leave{StartDate: leave.StartDate, EmployeeID: leave.EmployeeID}).Error
}
