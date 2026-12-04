package domain

import "github.com/golang-jwt/jwt/v5"

// TokenClaims — содержимое access-токена. Subject — userId сотрудника.
// ФИО и email берутся из AD при входе.
type TokenClaims struct {
	jwt.RegisteredClaims
	EmployeeID      int64  `json:"employeeId"`
	Login           string `json:"login"`
	FirstName       string `json:"firstName"`
	LastName        string `json:"lastName"`
	Email           string `json:"email"`
	DepartmentID    int64  `json:"departmentId"`
	SubDepartmentID *int64 `json:"subDepartmentId,omitempty"`
	PositionID      int64  `json:"positionId"`
	Role            string `json:"role"`
}
