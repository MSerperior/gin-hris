package models

type Position struct {
	BaseModel

	Title      string  `gorm:"type:varchar(255);not null" json:"title"`
	BaseSalary float64 `gorm:"type:decimal(10,2);not null" json:"base_salary"`

	Employees []Employee `gorm:"foreignKey:PositionID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"employees,omitempty"`
}
