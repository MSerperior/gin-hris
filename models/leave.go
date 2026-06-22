package models

type Leave struct {
	BaseModel

	StartDate string `gorm:"type:date;not null" json:"start_date"`
	EndDate   string `gorm:"type:date;not null" json:"end_date"`
	Reason    string `gorm:"type:varchar(255);not null" json:"reason"`
	Status    string `gorm:"type:varchar(255);not null" json:"status"`

	EmployeeID *uint     `gorm:"index" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
}
