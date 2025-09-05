package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"akshay.net/src/db"
	"akshay.net/src/handlers"
)

func main() {
	logger := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	dsn := "user=postgres password=root dbname=usermanagement sslmode=disable"
	db, err := db.OpenDB(dsn)
	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}
	application := &handlers.Application{DB: db, Logger: logger}
	application.Routers()
	fmt.Println("Starting the server...")

	fmt.Println("Server is running on port 8080")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
