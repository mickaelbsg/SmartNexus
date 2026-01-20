
package employee

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository defines the interface for employee data operations.
type Repository interface {
	Create(e Employee) (Employee, error)
	FindByID(id uuid.UUID) (Employee, error)
	FindByCPF(cpf string) (Employee, error)
	Query(filter EmployeeFilter) ([]Employee, int, error)
	Update(e Employee) (Employee, error)
	Delete(id uuid.UUID) error
	GetDistinctDepartments() ([]string, error)
}

// PGRepository implements Repository for PostgreSQL.
type PGRepository struct {
	db *sql.DB
}

// NewPGRepository creates a new PostgreSQL repository.
func NewPGRepository(db *sql.DB) *PGRepository {
	return &PGRepository{db: db}
}

// Create inserts a new employee into the database.
func (r *PGRepository) Create(e Employee) (Employee, error) {
	const q = `
		INSERT INTO employees (full_name, cpf, role, department, salary, admission_date, status, photo_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at`

	err := r.db.QueryRow(q,
		e.FullName, e.CPF, e.Role, e.Department, e.Salary, e.AdmissionDate, e.Status, e.PhotoURL, e.CreatedAt,
	).Scan(&e.ID, &e.CreatedAt)

	if err != nil {
		return Employee{}, fmt.Errorf("failed to create employee: %w", err)
	}
	return e, nil
}

// FindByID retrieves an employee by their ID.
func (r *PGRepository) FindByID(id uuid.UUID) (Employee, error) {
	const q = `
		SELECT id, full_name, cpf, role, department, salary, admission_date, status, photo_url, created_at
		FROM employees
		WHERE id = $1`

	var e Employee
	var photoURL sql.NullString
	err := r.db.QueryRow(q, id).Scan(
		&e.ID, &e.FullName, &e.CPF, &e.Role, &e.Department, &e.Salary, &e.AdmissionDate, &e.Status, &photoURL, &e.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return Employee{}, fmt.Errorf("employee not found with ID: %s", id)
	}
	if err != nil {
		return Employee{}, fmt.Errorf("failed to find employee by ID: %w", err)
	}
	e.PhotoURL = photoURL.String
	return e, nil
}

// FindByCPF retrieves an employee by their CPF.
func (r *PGRepository) FindByCPF(cpf string) (Employee, error) {
	const q = `
		SELECT id, full_name, cpf, role, department, salary, admission_date, status, photo_url, created_at
		FROM employees
		WHERE cpf = $1`

	var e Employee
	var photoURL sql.NullString
	err := r.db.QueryRow(q, cpf).Scan(
		&e.ID, &e.FullName, &e.CPF, &e.Role, &e.Department, &e.Salary, &e.AdmissionDate, &e.Status, &photoURL, &e.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return Employee{}, nil // Not found, return nil employee and no error
	}
	if err != nil {
		return Employee{}, fmt.Errorf("failed to find employee by CPF: %w", err)
	}
	e.PhotoURL = photoURL.String
	return e, nil
}

// Query retrieves a list of employees with optional filters and pagination.
func (r *PGRepository) Query(filter EmployeeFilter) ([]Employee, int, error) {
	baseQuery := `
		SELECT id, full_name, cpf, role, department, salary, admission_date, status, photo_url, created_at
		FROM employees`
	countQuery := `SELECT COUNT(*) FROM employees`

	var conditions []string
	var args []interface{}
	argCount := 1

	if filter.Department != "" {
		conditions = append(conditions, fmt.Sprintf("department ILIKE $%d", argCount))
		args = append(args, "%"+filter.Department+"%")
		argCount++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
		argCount++
	}

	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
		countQuery += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count first
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get employee count: %w", err)
	}

	// Add pagination
	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(baseQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query employees: %w", err)
	}
	defer rows.Close()

	var employees []Employee
	for rows.Next() {
		var e Employee
		var photoURL sql.NullString
		err := rows.Scan(
			&e.ID, &e.FullName, &e.CPF, &e.Role, &e.Department, &e.Salary, &e.AdmissionDate, &e.Status, &photoURL, &e.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan employee row: %w", err)
		}
		e.PhotoURL = photoURL.String
		employees = append(employees, e)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error during employee rows iteration: %w", err)
	}

	return employees, total, nil
}

// Update updates an existing employee's data.
func (r *PGRepository) Update(e Employee) (Employee, error) {
	const q = `
		UPDATE employees
		SET full_name = $1, cpf = $2, role = $3, department = $4, salary = $5, admission_date = $6, status = $7, photo_url = $8
		WHERE id = $9
		RETURNING id`

	_, err := r.db.Exec(q,
		e.FullName, e.CPF, e.Role, e.Department, e.Salary, e.AdmissionDate, e.Status, e.PhotoURL, e.ID,
	)
	if err != nil {
		return Employee{}, fmt.Errorf("failed to update employee %s: %w", e.ID, err)
	}
	return e, nil
}

// Delete removes an employee from the database.
func (r *PGRepository) Delete(id uuid.UUID) error {
	const q = `DELETE FROM employees WHERE id = $1`

	res, err := r.db.Exec(q, id)
	if err != nil {
		return fmt.Errorf("failed to delete employee %s: %w", id, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected after delete: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("employee with ID %s not found for deletion", id)
	}
	return nil
}

// GetDistinctDepartments retrieves all unique department names.
func (r *PGRepository) GetDistinctDepartments() ([]string, error) {
	const q = `SELECT DISTINCT department FROM employees WHERE department IS NOT NULL AND department != '' ORDER BY department ASC`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("failed to query distinct departments: %w", err)
	}
	defer rows.Close()

	var departments []string
	for rows.Next() {
		var department string
		if err := rows.Scan(&department); err != nil {
			return nil, fmt.Errorf("failed to scan department row: %w", err)
		}
		departments = append(departments, department)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during department rows iteration: %w", err)
	}
	return departments, nil
}
