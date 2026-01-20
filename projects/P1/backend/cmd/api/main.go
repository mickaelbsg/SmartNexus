
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SmartNexus/smartnexus-core/backend/internal/app/auth"
	"github.com/SmartNexus/smartnexus-core/backend/internal/app/employee"
	"github.com/SmartNexus/smartnexus-core/backend/internal/config"
	"github.com/SmartNexus/smartnexus-core/backend/internal/platform/database"
	"github.com/gorilla/mux"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error starting service: %v", err)
	}
}

func run() error {
	// =========================================================================
	// Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}
	log.Printf("Starting service on port %s", cfg.Port)

	// =========================================================================
	// Database
	db, err := database.OpenDB(cfg)
	if err != nil {
		return err
	}
	defer func() {
		log.Println("Closing database connection.")
		if err := db.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// =========================================================================
	// Initialize Application Layers
	employeeRepo := employee.NewPGRepository(db)
	employeeService := employee.NewService(employeeRepo)
	employeeHandlers := employee.NewHandlers(employeeService)

	authMiddleware := auth.NewAuthMiddleware(cfg.JWTSecret)

	// =========================================================================
	// Router Setup
	r := mux.NewRouter()

	// Public route for login (to get a JWT token)
	r.HandleFunc("/api/v1/login", employeeHandlers.Login).Methods("POST")

	// Apply authentication middleware to all /api/v1/employees routes
	employeeRouter := r.PathPrefix("/api/v1/employees").Subrouter()
	employeeRouter.Use(authMiddleware.Authenticate)

	employeeRouter.HandleFunc("", employeeHandlers.CreateEmployee).Methods("POST")
	employeeRouter.HandleFunc("", employeeHandlers.ListEmployees).Methods("GET")
	employeeRouter.HandleFunc("/{id}", employeeHandlers.GetEmployeeByID).Methods("GET")
	employeeRouter.HandleFunc("/{id}", employeeHandlers.UpdateEmployee).Methods("PUT")
	employeeRouter.HandleFunc("/{id}", employeeHandlers.DeleteEmployee).Methods("DELETE")

	// Route for departments (also protected as it relates to employee data)
	employeeRouter.HandleFunc("/departments", employeeHandlers.GetDepartments).Methods("GET")

	// =========================================================================
	// Start HTTP Server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("API listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	// =========================================================================
	// Shutdown
	osSignals := make(chan os.Signal, 1)
	signal.Notify(osSignals, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-osSignals:
		log.Printf("Caught signal %v: shutting down gracefully...", sig)

		// Give outstanding requests a little time to finish.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			server.Close()
			return fmt.Errorf("could not stop server gracefully: %w", err)
		}
	}

	return nil
}
