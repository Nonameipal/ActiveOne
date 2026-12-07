package domain

import (
	"strings"
	"time"
)

type Employee struct {
	ID              int64          `gorm:"primaryKey"                           json:"id"`
	UserID          *string        `gorm:"type:varchar(64);uniqueIndex"         json:"userId"`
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
	Roles           []EmployeeRole `gorm:"constraint:OnDelete:CASCADE"          json:"-"`
	CreatedAt       time.Time      `gorm:"not null;default:now()"               json:"createdAt"`
	UpdatedAt       time.Time      `gorm:"not null;default:now()"               json:"updatedAt"`
}

// Login — логин в AD. Он совпадает с частью email до «@»: HKamilov@activbank.tj → HKamilov.
func (e *Employee) Login() string {
	login, _, _ := strings.Cut(e.Email, "@")
	return login
}
