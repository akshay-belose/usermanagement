package handlers

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (app *Application) Routers() {
	router := mux.NewRouter()
	router.Handle("/users", http.HandlerFunc(app.GetUsers)).Methods("GET")
	router.Handle("/user", http.HandlerFunc(app.CreateUser)).Methods("POST")
	router.Handle("/user/{id}", http.HandlerFunc(app.UpdateUser)).Methods("PUT")
	router.Handle("/user/{id}", http.HandlerFunc(app.DeleteUser)).Methods("Delete")
	http.Handle("/", router)
}
