package main

import (
	"log"
	"net/http"
	"database/sql"

	 _ "github.com/go-sql-driver/mysql"

	"github.com/Jenna0430/Task-Management-Service/internal/handlers"
	"github.com/Jenna0430/Task-Management-Service/internal/routes"
)

func main() {
	db, err := sql.Open("mysql", "taskuser:password123@tcp(localhost:3306)/task_app")
	if err != nil {
		log.Fatal(err)
	}

	handler := &handlers.DepartmentHandler{DB: db}
	router := routes.SetupRoutes(handler)

	//start http server on port 8090
	log.Println("Server listening on :8090")
	log.Fatal(http.ListenAndServe(":8090", router))
}