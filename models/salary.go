package models

type Salary struct {
	BaseModel

	Period      string  `gorm:"type:date;not null" json:"period"` // YYYY-MM
	BasicSalary float64 `gorm:"type:decimal(10,2);not null" json:"basic_salary"`
	Allowance   float64 `gorm:"type:decimal(10,2);not null" json:"allowance"`
	Deduction   float64 `gorm:"type:decimal(10,2);not null" json:"deduction"`
	NetSalary   float64 `gorm:"type:decimal(10,2);not null" json:"net_salary"`

	EmployeeID *uint     `gorm:"index" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
}
