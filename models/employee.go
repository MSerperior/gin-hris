package models

type Employee struct {
	BaseModel

	NIK      string `gorm:"type:varchar(255);uniqueIndex;not null" json:"nik"`
	FullName string `gorm:"type:varchar(255);not null" json:"name"`
	Email    string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Status   string `gorm:"type:varchar(255);not null" json:"status"`

	PositionID *uint     `gorm:"index" json:"position_id"`
	Position   *Position `gorm:"foreignKey:PositionID" json:"position,omitempty"`

	DepartmentID *uint       `gorm:"index" json:"department_id"`
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
}
