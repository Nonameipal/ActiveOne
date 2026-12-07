package dto

import (
	"encoding/json"

	"ActiveOne/internal/domain"
)

type DepartmentResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SubDepartmentResponse struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	DepartmentID int64  `json:"departmentId"`
}

type PositionResponse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type EmployeeResponse struct {
	ID            int64                  `json:"id"`
	UserID        *string                `json:"userId"`
	Login         string                 `json:"login"`
	FirstName     string                 `json:"firstName"`
	LastName      string                 `json:"lastName"`
	Email         string                 `json:"email"`
	Phone         *string                `json:"phone"`
	Address       *string                `json:"address"`
	Role          string                 `json:"role"`
	IsActive      bool                   `json:"isActive"`
	Roles         map[string][]string    `json:"roles"`
	Department    *DepartmentResponse    `json:"department"`
	SubDepartment *SubDepartmentResponse `json:"subDepartment"`
	Position      *PositionResponse      `json:"position"`
}

type EmployeeListResponse struct {
	Items    []EmployeeResponse `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

func NewEmployeeResponse(e *domain.Employee) EmployeeResponse {
	res := EmployeeResponse{
		ID:        e.ID,
		UserID:    e.UserID,
		Login:     e.Login(),
		FirstName: e.FirstName,
		LastName:  e.LastName,
		Email:     e.Email,
		Phone:     e.Phone,
		Address:   e.Address,
		Role:      e.Role,
		IsActive:  e.IsActive,
		Roles:     make(map[string][]string),
	}
	for _, r := range e.Roles {
		res.Roles[r.Service] = append(res.Roles[r.Service], r.Role)
	}
	if e.Department != nil {
		d := NewDepartmentResponse(e.Department)
		res.Department = &d
	}
	if e.SubDepartment != nil {
		sd := NewSubDepartmentResponse(e.SubDepartment)
		res.SubDepartment = &sd
	}
	if e.Position != nil {
		p := NewPositionResponse(e.Position)
		res.Position = &p
	}
	return res
}

func NewDepartmentResponse(d *domain.Department) DepartmentResponse {
	return DepartmentResponse{ID: d.ID, Name: d.Name}
}

func NewSubDepartmentResponse(sd *domain.SubDepartment) SubDepartmentResponse {
	return SubDepartmentResponse{ID: sd.ID, Name: sd.Name, DepartmentID: sd.DepartmentID}
}

func NewPositionResponse(p *domain.Position) PositionResponse {
	return PositionResponse{ID: p.ID, Title: p.Title}
}

type Nullable[T any] struct {
	Set   bool
	Value *T
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type CreateEmployeeRequest struct {
	FirstName       string  `json:"firstName"`
	LastName        string  `json:"lastName"`
	Email           string  `json:"email"`
	Phone           *string `json:"phone"`
	Address         *string `json:"address"`
	DepartmentID    int64   `json:"departmentId"`
	SubDepartmentID *int64  `json:"subDepartmentId"`
	PositionID      int64   `json:"positionId"`
	Role            string  `json:"role"`
}

type UpdateEmployeeRequest struct {
	FirstName       *string          `json:"firstName"`
	LastName        *string          `json:"lastName"`
	Email           *string          `json:"email"`
	Phone           Nullable[string] `json:"phone" swaggertype:"string" extensions:"x-nullable"`
	Address         Nullable[string] `json:"address" swaggertype:"string" extensions:"x-nullable"`
	DepartmentID    *int64           `json:"departmentId"`
	SubDepartmentID Nullable[int64]  `json:"subDepartmentId" swaggertype:"integer" extensions:"x-nullable"`
	PositionID      *int64           `json:"positionId"`
	Role            *string          `json:"role"`
	IsActive        *bool            `json:"isActive"`
}

type DepartmentRequest struct {
	Name string `json:"name"`
}

type SubDepartmentRequest struct {
	Name         string `json:"name"`
	DepartmentID int64  `json:"departmentId"`
}

type PositionRequest struct {
	Title string `json:"title"`
}

type SetRoleRequest struct {
	Role string `json:"role"`
}
