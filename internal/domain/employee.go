package domain

import "time"

const (
	RoleSuperAdmin = "super_admin"
	RoleBasic      = "basic"
)

type Employee struct {
	ID              int64          `gorm:"primaryKey"                           json:"id"`
	UserID          *string        `gorm:"type:varchar(64);uniqueIndex"         json:"userId"`
	Login           *string        `gorm:"type:varchar(256);uniqueIndex"        json:"login"`
	FirstName       string         `gorm:"type:varchar(255);not null"           json:"firstName"`
	LastName        string         `gorm:"type:varchar(255);not null"           json:"lastName"`
	Email           string         `gorm:"type:varchar(255);not null"           json:"email"`
	Phone           *string        `gorm:"type:varchar(64)"                     json:"phone"`
	Address         *string        `gorm:"type:varchar(512)"                    json:"address"`
	DepartmentID    int64          `gorm:"not null;index"                       json:"departmentId"`
	Department      *Department    `gorm:"constraint:OnDelete:RESTRICT"         json:"department,omitempty"`
	SubDepartmentID *int64         `gorm:"index"                                json:"subDepartmentId"`
	SubDepartment   *SubDepartment `gorm:"constraint:OnDelete:RESTRICT"         json:"subDepartment,omitempty"`
	PositionID      int64          `gorm:"not null;index"                       json:"positionId"`
	Position        *Position      `gorm:"constraint:OnDelete:RESTRICT"         json:"position,omitempty"`
	Role            string         `gorm:"type:varchar(32);not null;default:'basic'" json:"role"`
	IsActive        bool           `gorm:"not null;default:true"                json:"isActive"`
	CreatedAt       time.Time      `gorm:"not null;default:now()"               json:"createdAt"`
	UpdatedAt       time.Time      `gorm:"not null;default:now()"               json:"updatedAt"`
}

func IsValidRole(role string) bool {
	return role == RoleSuperAdmin || role == RoleBasic
}
