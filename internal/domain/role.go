package domain

import (
	"slices"
	"time"
)

// Service — сервис и роли, которые в нём можно выдать.
// AdminRole выдаёт только super_admin; её владелец раздаёт остальные роли своего сервиса.
type Service struct {
	Name      string   `json:"service"`
	AdminRole string   `json:"adminRole"`
	Roles     []string `json:"roles"`
}

var Services = []Service{
	{Name: "post", AdminRole: "admin", Roles: []string{"admin"}},
	{Name: "currency", AdminRole: "admin", Roles: []string{
		"admin", "operator", "branch_head", "currency_control", "currency_controller", "compliance", "internal_audit",
	}},
	{Name: "onboarding", AdminRole: "hr", Roles: []string{"hr", "mentor", "basic"}},
}

func FindService(name string) (Service, bool) {
	i := slices.IndexFunc(Services, func(s Service) bool { return s.Name == name })
	if i < 0 {
		return Service{}, false
	}
	return Services[i], true
}

func (s Service) HasRole(role string) bool {
	return slices.Contains(s.Roles, role)
}

type EmployeeRole struct {
	EmployeeID int64     `gorm:"primaryKey"                  json:"employeeId"`
	Service    string    `gorm:"primaryKey;type:varchar(32)" json:"service"`
	Role       string    `gorm:"primaryKey;type:varchar(32)" json:"role"`
	CreatedAt  time.Time `gorm:"not null;default:now()"      json:"createdAt"`
}

const (
	RoleAdded   = "added"
	RoleRemoved = "removed"
)

// RoleHistory — кто, кому и когда выдал (added) или снял (removed) роль.
// ChangedBy пустой, если роль менял внутренний сервис по X-Service-Key.
type RoleHistory struct {
	ID         int64     `gorm:"primaryKey"                json:"id"`
	EmployeeID int64     `gorm:"not null;index"            json:"employeeId"`
	Service    string    `gorm:"type:varchar(32);not null" json:"service"`
	Role       string    `gorm:"type:varchar(32);not null" json:"role"`
	Action     string    `gorm:"type:varchar(16);not null" json:"action"`
	ChangedBy  *int64    `json:"changedBy"`
	CreatedAt  time.Time `gorm:"not null;default:now()"    json:"createdAt"`
}

func (RoleHistory) TableName() string {
	return "role_history"
}
