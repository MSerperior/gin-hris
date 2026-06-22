package models

import "gorm.io/gorm"

type Department struct {
	BaseModel

	Name string `gorm:"type:varchar(255);not null" json:"name"`
	Code string `gorm:"type:varchar(100);uniqueIndex;not null" json:"code"`

	Employees []Employee `gorm:"foreignKey:DepartmentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"employees,omitempty"`
}

func GetAllDepartments(db *gorm.DB) ([]Department, error) {
	var departments []Department
	err := db.Find(&departments).Error

	return departments, err
}

func GetDepartmentByID(db *gorm.DB, id uint64) (*Department, error) {
	var department Department
	err := db.First(&department, id).Error

	return &department, err
}

func CreateDepartment(db *gorm.DB, department *Department) error {
	return db.Create(department).Error
}

func UpdateDepartment(db *gorm.DB, department *Department) error {
	return db.Save(department).Error
}

func DeleteDepartment(db *gorm.DB, id uint) error {
	return db.Delete(&Department{}, id).Error
}
