package main

import (
	"log"
	"net/http"

	"github.com/nikhil6392/golang-backend/fundamentals/internal/handler"
)

func main() {
	http.HandleFunc("/users", handler.GetUsers)

	log.Println("Server is running on :8080")
	http.ListenAndServe(":8080", nil)
}