package seeders

import (
	"time"

	"gin-hris/models"
)

type AttendanceSeeder struct{}

func (s AttendanceSeeder) Name() string {
	return "AttendanceSeeder"
}

func (s AttendanceSeeder) Seed() error {
	var alice models.Employee
	var bob models.Employee

	if err := db.First(&alice, "nik = ?", "10001").Error; err != nil {
		return err
	}
	if err := db.First(&bob, "nik = ?", "10002").Error; err != nil {
		return err
	}

	checkInMorning, _ := time.Parse("15:04", "08:30")
	checkOutEvening, _ := time.Parse("15:04", "17:30")
	lateCheckIn, _ := time.Parse("15:04", "09:15")

	aliceID := uint(alice.ID)
	bobID := uint(bob.ID)

	attendances := []models.Attendance{
		{Date: "2026-06-01", CheckIn: checkInMorning, CheckOut: checkOutEvening, Status: "PRESENT", EmployeeID: &aliceID},
		{Date: "2026-06-02", CheckIn: checkInMorning, CheckOut: checkOutEvening, Status: "PRESENT", EmployeeID: &aliceID},
		{Date: "2026-06-03", CheckIn: lateCheckIn, CheckOut: checkOutEvening, Status: "PRESENT", EmployeeID: &aliceID},
		{Date: "2026-06-01", CheckIn: checkInMorning, CheckOut: checkOutEvening, Status: "PRESENT", EmployeeID: &bobID},
		{Date: "2026-06-02", CheckIn: checkInMorning, CheckOut: checkOutEvening, Status: "PRESENT", EmployeeID: &bobID},
	}

	for _, attendance := range attendances {
		if err := db.FirstOrCreate(&attendance, models.Attendance{Date: attendance.Date, EmployeeID: attendance.EmployeeID}).Error; err != nil {
			return err
		}
	}

	return nil
}
