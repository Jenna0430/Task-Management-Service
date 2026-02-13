package repository

import (
	"database/sql"
	"github.com/Jenna0430/Task-Management-Service/internal/models"
)

func CreateDepartment(db *sql.DB, name string) error {
	query := "INSERT INTO department (name) VALUES (?)"
	_, err := db.Exec(query, name)
	return err
} 

func GetDepartmentByID(db *sql.DB, id int)(*models.Department, error) {

	query := "SELECT id, name FROM department WHERE id = ?"
	row := db.QueryRow(query, id)

	department := &models.Department{}
	err := row.Scan(&department.ID, &department.Name)
	if err != nil {
		return nil, err
	}
	return department, nil
}

func GetAllDepartments(db *sql.DB)([]models.Department, error) {
	query := "SELECT id, name FROM department"

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var departments []models.Department

	for rows.Next() {
		var dept models.Department
		err := rows.Scan(&dept.ID, &dept.Name)
		if err != nil {
			return nil, err
		}
		departments = append(departments, dept)
	}
	return departments, nil
}

func UpdateDepartment(db *sql.DB, id int, name string) error {
	query := "UPDATE department SET name = ? WHERE id = ?"
	_, err := db.Exec(query, name, id)
	return err
}

func DeleteDepartment(db *sql.DB, id int) error {
	query := "DELETE FROM department WHERE id = ?"
	_, err := db.Exec(query, id)
	return err
}