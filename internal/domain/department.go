package domain

import "time"

type Department struct {
	ID        int64     `gorm:"primaryKey"                        json:"id"`
	Name      string    `gorm:"type:varchar(255);not null"        json:"name"`
	CreatedAt time.Time `gorm:"not null;default:now()"            json:"createdAt"`
	UpdatedAt time.Time `gorm:"not null;default:now()"            json:"updatedAt"`
}

type SubDepartment struct {
	ID           int64       `gorm:"primaryKey"                   json:"id"`
	Name         string      `gorm:"type:varchar(255);not null"   json:"name"`
	DepartmentID int64       `gorm:"not null;index"               json:"departmentId"`
	Department   *Department `gorm:"constraint:OnDelete:RESTRICT" json:"department,omitempty"`
	CreatedAt    time.Time   `gorm:"not null;default:now()"       json:"createdAt"`
	UpdatedAt    time.Time   `gorm:"not null;default:now()"       json:"updatedAt"`
}

type Position struct {
	ID        int64     `gorm:"primaryKey"                        json:"id"`
	Title     string    `gorm:"type:varchar(255);not null"        json:"title"`
	CreatedAt time.Time `gorm:"not null;default:now()"            json:"createdAt"`
	UpdatedAt time.Time `gorm:"not null;default:now()"            json:"updatedAt"`
}
