package main

import (
	"log"
	"net/http"

	"github.com/nikhil6392/golang-backend/fundamentals/internal/handler"
)

func main() {
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetUsers(w, r)
		case http.MethodPost:
			handler.CreateUser(w, r)
		
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server is running on :8080")
	http.ListenAndServe(":8080", nil)
}