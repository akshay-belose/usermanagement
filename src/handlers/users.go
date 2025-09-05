package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"akshay.net/src/models"
	"github.com/gorilla/mux"
)

func (app *Application) GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Fetching users..."))
	result, err := app.DB.Query("Select id, name, email, created_at from users")
	if err != nil {
		app.Logger.Fatalf("Unable to fetch the users. %s", err)
	}

	var users []models.User

	for result.Next() {
		var u models.User
		if err := result.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			http.Error(w, "Error scanning data", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
	}
}

func (app Application) CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		app.Logger.Fatalf("Error while parsing form")
	}

	user := &models.User{
		Name:           r.PostForm.Get("name"),
		Email:          r.PostForm.Get("email"),
		HashedPassword: r.PostForm.Get("password"),
		CreatedAt:      time.Now(),
	}
	sqlStatement := `INSERT INTO users (name, email, hashed_password, created_at) VALUES ($1, $2, $3, $4) RETURNING id`
	err = app.DB.QueryRow(sqlStatement, user.Name, user.Email, user.HashedPassword, user.CreatedAt).Scan(&user.ID)
	if err != nil {
		panic(err)
	}

	response := GenericResponse[models.User]{Message: "Record inserted successfully", Data: *user}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (app Application) UpdateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		app.Logger.Fatal(err)
	}
	vars := mux.Vars(r) // <── read from request
	idStr := vars["id"]
	id, _ := strconv.Atoi(idStr)
	user := &models.UpdateUser{}
	valuesToUdpdate := []string{}

	for key, values := range r.PostForm {
		if strings.ToLower(key) == "name" {
			user.Name = values[0]
			valuesToUdpdate = append(valuesToUdpdate, fmt.Sprintf("name = '%s'", user.Name))
		} else if strings.ToLower(key) == "email" {
			user.Email = values[0]
			valuesToUdpdate = append(valuesToUdpdate, fmt.Sprintf("email = '%s'", user.Email))
		} else if strings.ToLower(key) == "password" {
			user.HashedPassword = values[0]
			valuesToUdpdate = append(valuesToUdpdate, fmt.Sprintf("password = '%s'", user.HashedPassword))
		}
	}
	conditions := strings.Join(valuesToUdpdate, ", ")
	query := fmt.Sprintf("Update users set %s where id = %d RETURNING id", conditions, id)
	app.Logger.Println("Query for updating user", query)
	err = app.DB.QueryRow(query).Scan(&id)
	if err != nil {
		app.Logger.Fatal("Error occurred ", err)
	}
	response := GenericResponse[models.User]{Message: "User updated", Data: models.User{ID: int64(id)}}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (app *Application) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, _ := strconv.Atoi(idStr)
	query := "DELETE FROM USERS WHERE id = $1"
	result, err := app.DB.Exec(query, id)
	if err != nil {
		app.Logger.Printf("Error occurred while executing the query", err)
	}
	row, _ := result.RowsAffected()
	if row == 0 {
		response := GenericResponse[models.User]{Message: "User not found"}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}
	response := GenericResponse[models.User]{Message: "User deleted successfully"}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
