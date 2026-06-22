package models

import "time"

type Attendance struct {
	BaseModel

	Date     string    `gorm:"type:date;not null" json:"date"`
	CheckIn  time.Time `gorm:"type:time;not null" json:"check_in"`
	CheckOut time.Time `gorm:"type:time;not null" json:"check_out"`
	Status   string    `gorm:"type:varchar(255);not null" json:"status"`

	EmployeeID *uint     `gorm:"index" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
}
