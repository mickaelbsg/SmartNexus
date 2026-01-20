
package employee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Define custom errors
var (
	ErrNotFound       = errors.New("employee not found")
	ErrCPFAlreadyExists = errors.New("CPF already registered")
	ErrInvalidInput   = errors.New("invalid input data")
)

// Service defines the business logic for employee operations.
type Service struct {
	repo Repository
}

// NewService creates a new employee service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateEmployee handles the creation of a new employee.
func (s *Service) CreateEmployee(ctx context.Context, req NewEmployeeRequest) (Employee, error) {
	// Validate required fields
	if req.FullName == "" || req.CPF == "" {
		return Employee{}, ErrInvalidInput
	}

	// Basic CPF format validation (can be enhanced with regex)
	if len(req.CPF) != 14 || req.CPF[3] != '.' || req.CPF[7] != '.' || req.CPF[11] != '-' {
		// This is a simple check, a proper CPF validation regex is recommended
		// For example: ^\d{3}\.\d{3}\.\d{3}-\d{2}$
		return Employee{}, fmt.Errorf("%w: invalid CPF format", ErrInvalidInput)
	}

	// Check for duplicate CPF
	existingEmployee, err := s.repo.FindByCPF(req.CPF)
	if err != nil && err != sql.ErrNoRows {
		return Employee{}, fmt.Errorf("failed to check for duplicate CPF: %w", err)
	}
	if existingEmployee.CPF == req.CPF {
		return Employee{}, ErrCPFAlreadyExists
	}

	employee := Employee{
		ID:            uuid.New(), // Generate UUID here
		FullName:      req.FullName,
		CPF:           req.CPF,
		Role:          req.Role,
		Department:    req.Department,
		Salary:        req.Salary,
		AdmissionDate: req.AdmissionDate,
		Status:        true, // Default to active
		PhotoURL:      req.PhotoURL,
		CreatedAt:     time.Now(),
	}

	createdEmployee, err := s.repo.Create(employee)
	if err != nil {
		return Employee{}, fmt.Errorf("service failed to create employee: %w", err)
	}
	return createdEmployee, nil
}

// GetEmployeeByID retrieves a single employee by ID.
func (s *Service) GetEmployeeByID(ctx context.Context, id uuid.UUID) (Employee, error) {
	employee, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "employee not found") { // Check for custom error message
			return Employee{}, ErrNotFound
		}
		return Employee{}, fmt.Errorf("service failed to get employee by ID: %w", err)
	}
	return employee, nil
}

// ListEmployees retrieves employees with pagination and filters.
func (s *Service) ListEmployees(ctx context.Context, filter EmployeeFilter) (PaginatedEmployees, error) {
	// Apply default limit/offset if not provided
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	employees, total, err := s.repo.Query(filter)
	if err != nil {
		return PaginatedEmployees{}, fmt.Errorf("service failed to list employees: %w", err)
	}

	return PaginatedEmployees{
		Employees: employees,
		Total:     total,
		Limit:     filter.Limit,
		Offset:    filter.Offset,
	}, nil
}

// UpdateEmployee handles the update of an existing employee.
func (s *Service) UpdateEmployee(ctx context.Context, id uuid.UUID, req UpdateEmployeeRequest) (Employee, error) {
	existingEmployee, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "employee not found") {
			return Employee{}, ErrNotFound
		}
		return Employee{}, fmt.Errorf("failed to retrieve employee for update: %w", err)
	}

	// Apply updates
	if req.FullName != nil {
		existingEmployee.FullName = *req.FullName
	}
	if req.CPF != nil {
		// Check for duplicate CPF if it's being updated and is different from current
		if existingEmployee.CPF != *req.CPF {
			// Basic CPF format validation
			if len(*req.CPF) != 14 || (*req.CPF)[3] != '.' || (*req.CPF)[7] != '.' || (*req.CPF)[11] != '-' {
				return Employee{}, fmt.Errorf("%w: invalid CPF format", ErrInvalidInput)
			}
			duplicateEmployee, err := s.repo.FindByCPF(*req.CPF)
			if err != nil && err != sql.ErrNoRows {
				return Employee{}, fmt.Errorf("failed to check for duplicate CPF during update: %w", err)
			}
			if duplicateEmployee.CPF == *req.CPF && duplicateEmployee.ID != id {
				return Employee{}, ErrCPFAlreadyExists
			}
		}
		existingEmployee.CPF = *req.CPF
	}
	if req.Role != nil {
		existingEmployee.Role = *req.Role
	}
	if req.Department != nil {
		existingEmployee.Department = *req.Department
	}
	if req.Salary != nil {
		existingEmployee.Salary = *req.Salary
	}
	if req.AdmissionDate != nil {
		existingEmployee.AdmissionDate = *req.AdmissionDate
	}
	if req.Status != nil {
		existingEmployee.Status = *req.Status
	}
	if req.PhotoURL != nil {
		existingEmployee.PhotoURL = *req.PhotoURL
	}

	updatedEmployee, err := s.repo.Update(existingEmployee)
	if err != nil {
		return Employee{}, fmt.Errorf("service failed to update employee: %w", err)
	}
	return updatedEmployee, nil
}

// DeleteEmployee handles the deletion of an employee.
func (s *Service) DeleteEmployee(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found for deletion") { // Check custom error message from repo
			return ErrNotFound
		}
		return fmt.Errorf("service failed to delete employee: %w", err)
	}
	return nil
}

// GetDistinctDepartments gets a list of all unique departments.
func (s *Service) GetDistinctDepartments(ctx context.Context) ([]string, error) {
	departments, err := s.repo.GetDistinctDepartments()
	if err != nil {
		return nil, fmt.Errorf("service failed to get distinct departments: %w", err)
	}
	return departments, nil
}
