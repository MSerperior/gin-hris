package models

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type EmployeeFilter struct {
	Search       string
	DepartmentID *uint
	PositionID   *uint
	Status       string
}

func ExistsDepartment(db *gorm.DB, id uint) bool {
	return !errors.Is(db.First(&Department{}, id).Error, gorm.ErrRecordNotFound)
}

func ExistsPosition(db *gorm.DB, id uint) bool {
	return !errors.Is(db.First(&Position{}, id).Error, gorm.ErrRecordNotFound)
}

func ExistsEmployee(db *gorm.DB, id uint) bool {
	return !errors.Is(db.First(&Employee{}, id).Error, gorm.ErrRecordNotFound)
}

func GetAllPositions(db *gorm.DB) ([]Position, error) {
	var positions []Position
	err := db.Find(&positions).Error

	return positions, err
}

func GetPositionByID(db *gorm.DB, id uint64) (*Position, error) {
	var position Position
	err := db.First(&position, id).Error

	return &position, err
}

func CreatePosition(db *gorm.DB, position *Position) error {
	return db.Create(position).Error
}

func UpdatePosition(db *gorm.DB, position *Position) error {
	return db.Save(position).Error
}

func DeletePosition(db *gorm.DB, id uint) error {
	return db.Delete(&Position{}, id).Error
}

func CreateEmployee(db *gorm.DB, employee *Employee) error {
	return db.Create(employee).Error
}

func GetEmployeeByID(db *gorm.DB, id uint64) (*Employee, error) {
	var employee Employee
	err := db.Preload("Department").Preload("Position").First(&employee, id).Error

	return &employee, err
}

func FindEmployees(db *gorm.DB, filter EmployeeFilter) ([]Employee, error) {
	var employees []Employee
	query := db.Preload("Department").Preload("Position")

	if filter.Search != "" {
		like := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(full_name) LIKE ? OR LOWER(nik) LIKE ? OR LOWER(email) LIKE ?", like, like, like)
	}

	if filter.DepartmentID != nil {
		query = query.Where("department_id = ?", *filter.DepartmentID)
	}

	if filter.PositionID != nil {
		query = query.Where("position_id = ?", *filter.PositionID)
	}

	if filter.Status != "" {
		query = query.Where("status = ?", strings.ToUpper(filter.Status))
	}

	err := query.Find(&employees).Error
	return employees, err
}

func UpdateEmployee(db *gorm.DB, employee *Employee) error {
	return db.Save(employee).Error
}

func CreateAttendance(db *gorm.DB, attendance *Attendance) error {
	return db.Create(attendance).Error
}

func CreateLeave(db *gorm.DB, leave *Leave) error {
	return db.Create(leave).Error
}

func ApproveLeave(db *gorm.DB, id uint) (*Leave, error) {
	var leave Leave
	if err := db.First(&leave, id).Error; err != nil {
		return nil, err
	}

	leave.Status = "APPROVED"
	if err := db.Save(&leave).Error; err != nil {
		return nil, err
	}

	return &leave, nil
}

func CalculateSalariesForPeriod(db *gorm.DB, periodDate string) ([]Salary, error) {
	var employees []Employee
	if err := db.Preload("Position").Preload("Department").Find(&employees).Error; err != nil {
		return nil, err
	}

	var salaries []Salary

	for _, employee := range employees {
		if employee.PositionID == nil || employee.Position == nil {
			continue
		}

		attendanceCount, err := countAttendanceForPeriod(db, employee.ID, periodDate)
		if err != nil {
			return nil, err
		}

		approvedLeaves, err := countApprovedLeaves(db, employee.ID, periodDate)
		if err != nil {
			return nil, err
		}

		allowance := float64(attendanceCount) * 100000.0
		deduction := float64(max(0, 20-int(attendanceCount))) * 50000.0
		deduction += float64(approvedLeaves) * 25000.0
		netSalary := employee.Position.BaseSalary + allowance - deduction

		empID := uint(employee.ID)
		salary := Salary{
			Period:      periodDate,
			BasicSalary: employee.Position.BaseSalary,
			Allowance:   allowance,
			Deduction:   deduction,
			NetSalary:   netSalary,
			EmployeeID:  &empID,
		}

		var existing Salary
		err = db.Where("period = ? AND employee_id = ?", periodDate, employee.ID).First(&existing).Error
		if err == nil {
			existing.BasicSalary = salary.BasicSalary
			existing.Allowance = salary.Allowance
			existing.Deduction = salary.Deduction
			existing.NetSalary = salary.NetSalary
			if err = db.Save(&existing).Error; err != nil {
				return nil, err
			}
			salaries = append(salaries, existing)
			continue
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&salary).Error; err != nil {
				return nil, err
			}
			salaries = append(salaries, salary)
			continue
		}

		return nil, err
	}

	return salaries, nil
}

func GetSalariesByPeriod(db *gorm.DB, periodDate string) ([]Salary, error) {
	var salaries []Salary
	err := db.Preload("Employee").Where("period = ?", periodDate).Find(&salaries).Error
	return salaries, err
}

func countAttendanceForPeriod(db *gorm.DB, employeeID uint64, periodDate string) (int64, error) {
	var count int64
	prefix := periodDate[:7] + "%"
	if err := db.Model(&Attendance{}).
		Where("employee_id = ? AND date LIKE ?", employeeID, prefix).
		Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

func countApprovedLeaves(db *gorm.DB, employeeID uint64, periodDate string) (int64, error) {
	var count int64
	prefix := periodDate[:7] + "%"
	if err := db.Model(&Leave{}).
		Where("employee_id = ? AND status = ? AND start_date LIKE ?", employeeID, "APPROVED", prefix).
		Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

func max(a, b int) int {
	if a >= b {
		return a
	}
	return b
}
