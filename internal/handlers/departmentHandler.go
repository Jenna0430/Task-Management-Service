package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/Jenna0430/Task-Management-Service/internal/models"
	"github.com/Jenna0430/Task-Management-Service/internal/repository"
)

type DepartmentHandler struct {
	DB *sql.DB
}



func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	
	var dept models.Department
	err := json.NewDecoder(r.Body).Decode(&dept)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	err = repository.CreateDepartment(h.DB, dept.Name)
	if err != nil{
		log.Println("DB ERROR:", err)
		http.Error(w, "Failed to create department", http.StatusInternalServerError)
		return 
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *DepartmentHandler) GetDepartmentByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	
	dept, err := repository.GetDepartmentByID(h.DB, id)
	if err != nil{
		http.Error(w, "Department not found", http.StatusNotFound)
		return
	}

	//convert the department object to JSON and send it in response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

func (h *DepartmentHandler) GetAllDepartments(w http.ResponseWriter, r *http.Request) {
	departments, err := repository.GetAllDepartments(h.DB)
	if err != nil {
		http.Error(w, "Failed to fetch departments", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(departments)
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	// Implementation for updating a department
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var dept models.Department
	err = json.NewDecoder(r.Body).Decode(&dept)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	err = repository.UpdateDepartment(h.DB, id, dept.Name)
	if err != nil {
		log.Println("DB ERROR:", err)
		http.Error(w, "Failed to update department", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	// Implementation for deleting a department
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = repository.DeleteDepartment(h.DB, id)
	if err != nil {
		log.Println("DB ERROR:", err)
		http.Error(w, "Failed to delete department", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}