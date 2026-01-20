
package employee

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/SmartNexus/smartnexus-core/backend/internal/platform/web"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Handlers manages employee HTTP requests.
type Handlers struct {
	service *Service
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(s *Service) *Handlers {
	return &Handlers{service: s}
}

// CreateEmployee handles POST requests to create a new employee.
func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var req NewEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		web.RespondError(w, "invalid request payload", http.StatusBadRequest)
		return
	}

	employee, err := h.service.CreateEmployee(r.Context(), req)
	if err != nil {
		log.Printf("ERROR: CreateEmployee - %v", err)
		if errors.Is(err, ErrCPFAlreadyExists) {
			web.RespondError(w, err.Error(), http.StatusConflict) // 409 Conflict for duplicate CPF
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			web.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		web.RespondError(w, "failed to create employee", http.StatusInternalServerError)
		return
	}

	web.Respond(w, employee, http.StatusCreated)
}

// GetEmployeeByID handles GET requests to retrieve an employee by ID.
func (h *Handlers) GetEmployeeByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		web.RespondError(w, "invalid employee ID format", http.StatusBadRequest)
		return
	}

	employee, err := h.service.GetEmployeeByID(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: GetEmployeeByID - %v", err)
		if errors.Is(err, ErrNotFound) {
			web.RespondError(w, err.Error(), http.StatusNotFound)
			return
		}
		web.RespondError(w, "failed to retrieve employee", http.StatusInternalServerError)
		return
	}

	web.Respond(w, employee, http.StatusOK)
}

// ListEmployees handles GET requests to retrieve a list of employees.
func (h *Handlers) ListEmployees(w http.ResponseWriter, r *http.Request) {
	var filter EmployeeFilter

	// Parse query parameters for filters and pagination
	query := r.URL.Query()

	if dept := query.Get("department"); dept != "" {
		filter.Department = dept
	}

	if statusStr := query.Get("status"); statusStr != "" {
		statusBool, err := strconv.ParseBool(statusStr)
		if err != nil {
			web.RespondError(w, "invalid status parameter", http.StatusBadRequest)
			return
		}
		filter.Status = &statusBool
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit <= 0 {
		filter.Limit = 10 // Default limit
	} else {
		filter.Limit = limit
	}

	offset, err := strconv.Atoi(query.Get("offset"))
	if err != nil || offset < 0 {
		filter.Offset = 0 // Default offset
	} else {
		filter.Offset = offset
	}

	paginatedEmployees, err := h.service.ListEmployees(r.Context(), filter)
	if err != nil {
		log.Printf("ERROR: ListEmployees - %v", err)
		web.RespondError(w, "failed to retrieve employees", http.StatusInternalServerError)
		return
	}

	web.Respond(w, paginatedEmployees, http.StatusOK)
}

// UpdateEmployee handles PUT requests to update an employee.
func (h *Handlers) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		web.RespondError(w, "invalid employee ID format", http.StatusBadRequest)
		return
	}

	var req UpdateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		web.RespondError(w, "invalid request payload", http.StatusBadRequest)
		return
	}

	updatedEmployee, err := h.service.UpdateEmployee(r.Context(), id, req)
	if err != nil {
		log.Printf("ERROR: UpdateEmployee - %v", err)
		if errors.Is(err, ErrNotFound) {
			web.RespondError(w, err.Error(), http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrCPFAlreadyExists) {
			web.RespondError(w, err.Error(), http.StatusConflict) // 409 Conflict for duplicate CPF
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			web.RespondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		web.RespondError(w, "failed to update employee", http.StatusInternalServerError)
		return
	}

	web.Respond(w, updatedEmployee, http.StatusOK)
}

// DeleteEmployee handles DELETE requests to remove an employee.
func (h *Handlers) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		web.RespondError(w, "invalid employee ID format", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteEmployee(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: DeleteEmployee - %v", err)
		if errors.Is(err, ErrNotFound) {
			web.RespondError(w, err.Error(), http.StatusNotFound)
			return
		}
		web.RespondError(w, "failed to delete employee", http.StatusInternalServerError)
		return
	}

	web.Respond(w, map[string]string{"message": "employee deleted successfully"}, http.StatusOK)
}

// GetDepartments handles GET requests to retrieve distinct departments.
func (h *Handlers) GetDepartments(w http.ResponseWriter, r *http.Request) {
	departments, err := h.service.GetDistinctDepartments(r.Context())
	if err != nil {
		log.Printf("ERROR: GetDepartments - %v", err)
		web.RespondError(w, "failed to retrieve departments", http.StatusInternalServerError)
		return
	}

	web.Respond(w, DepartmentList{Departments: departments}, http.StatusOK)
}

// Login (dummy for JWT generation, not a full authentication system)
// This is for testing the JWT middleware. In a real app, this would involve
// user credentials validation against a 'users' table.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	// For demonstration, let's assume a successful login always generates a token for a dummy user ID.
	// In a real application, you'd validate username/password from the request body.
	const dummyUserID = "auth-user-123"
	const tokenExpiration = time.Hour * 24 // 24 hours

	cfg, err := config.LoadConfig() // Assuming config can be reloaded or passed in
	if err != nil {
		web.RespondError(w, "failed to load config for JWT", http.StatusInternalServerError)
		return
	}

	token, err := jwt.GenerateToken(dummyUserID, cfg.JWTSecret, tokenExpiration)
	if err != nil {
		log.Printf("ERROR: Login - failed to generate token: %v", err)
		web.RespondError(w, "failed to generate authentication token", http.StatusInternalServerError)
		return
	}

	web.Respond(w, map[string]string{"token": token, "message": fmt.Sprintf("Use this token to access protected routes. Expires in %v", tokenExpiration)}, http.StatusOK)
}

