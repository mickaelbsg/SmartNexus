
package employee

import (
	"time"

	"github.com/google/uuid"
)

// Employee represents an employee in the system.
type Employee struct {
	ID           uuid.UUID `json:"id"`
	FullName     string    `json:"fullName"`
	CPF          string    `json:"cpf"`
	Role         string    `json:"role"`
	Department   string    `json:"department"`
	Salary       float64   `json:"salary"`
	AdmissionDate time.Time `json:"admissionDate"`
	Status       bool      `json:"status"`
	PhotoURL     string    `json:"photoUrl"`
	CreatedAt    time.Time `json:"createdAt"`
}

// NewEmployeeRequest represents the data for creating a new employee.
type NewEmployeeRequest struct {
	FullName     string    `json:"fullName"`
	CPF          string    `json:"cpf"`
	Role         string    `json:"role"`
	Department   string    `json:"department"`
	Salary       float64   `json:"salary"`
	AdmissionDate time.Time `json:"admissionDate"`
	PhotoURL     string    `json:"photoUrl"`
}

// UpdateEmployeeRequest represents the data for updating an existing employee.
type UpdateEmployeeRequest struct {
	FullName     *string    `json:"fullName"`
	CPF          *string    `json:"cpf"`
	Role         *string    `json:"role"`
	Department   *string    `json:"department"`
	Salary       *float64   `json:"salary"`
	AdmissionDate *time.Time `json:"admissionDate"`
	Status       *bool      `json:"status"`
	PhotoURL     *string    `json:"photoUrl"`
}

// EmployeeFilter represents filters for listing employees.
type EmployeeFilter struct {
	Department string `json:"department"`
	Status     *bool  `json:"status"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// PaginatedEmployees represents a paginated list of employees.
type PaginatedEmployees struct {
	Employees []Employee `json:"employees"`
	Total     int        `json:"total"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

// DepartmentList represents a list of distinct departments.
type DepartmentList struct {
	Departments []string `json:"departments"`
}
