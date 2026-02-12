package routes

import (
	"github.com/Jenna0430/Task-Management-Service/internal/handlers"
	"github.com/gorilla/mux"
)

func SetupRoutes(h *handlers.DepartmentHandler) *mux.Router {
	//create a new router
	r := mux.NewRouter()

	//define http routes using the router
	r.HandleFunc("/department", h.CreateDepartment).Methods("POST")
    r.HandleFunc("/department", h.GetAllDepartments).Methods("GET")
	r.HandleFunc("/department/{id}", h.GetDepartmentByID).Methods("GET")
	// r.HandlerFunc("/department/{id}", updateDepartmentHandler).Methods("PUT")
	// r.HandlerFunc("/department/{id}", deleteDepartmentHandler).Methods("DELETE")

	return r
	
}