package routes

import (
	"net/http"

	"github.com/Jenna0430/Task-Management-Service/internal/handlers"
	"github.com/Jenna0430/Task-Management-Service/internal/middleware"
	"github.com/gorilla/mux"
)

func SetupRoutes(h *handlers.DepartmentHandler) *mux.Router {
	//create a new router
	r := mux.NewRouter()

	//define http routes using the router
	r.HandleFunc("/login", handlers.Login).Methods("POST")
	//protected routes
	r.Handle("/department", middleware.JWTAuth(http.HandlerFunc(h.CreateDepartment))).Methods("POST")
	r.Handle("/department", middleware.JWTAuth(http.HandlerFunc(h.GetAllDepartments))).Methods("GET")
	r.Handle("/department{id}", middleware.JWTAuth(http.HandlerFunc(h.GetDepartmentByID))).Methods("GET")
	r.Handle("/department{id}", middleware.JWTAuth(http.HandlerFunc(h.UpdateDepartment))).Methods("PUT")
	r.Handle("/department{id}", middleware.JWTAuth(http.HandlerFunc(h.DeleteDepartment))).Methods("DELETE")

	return r

}
