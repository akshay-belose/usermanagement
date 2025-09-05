package handlers

import (
	"database/sql"
	"log"
)

type Application struct {
	DB     *sql.DB
	Logger *log.Logger
}

type GenericResponse[T any] struct {
	Message string
	Data    T
}
