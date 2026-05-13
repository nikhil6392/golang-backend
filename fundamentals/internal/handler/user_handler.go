package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/nikhil6392/golang-backend/fundamentals/internal/model"
	"github.com/nikhil6392/golang-backend/fundamentals/internal/service"
)

func GetUsers(w http.ResponseWriter, r *http.Request){
	idParam := r.URL.Query().Get("id")

	if idParam != "" {

		id, err := strconv.Atoi(idParam)

		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		user := service.GetUser(id)

		if user == nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
		return
	}

	 users := service.GetUsers()

	 w.Header().Set("Content-Type", "application/json")
	 json.NewEncoder(w).Encode(users)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user model.User

	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if user.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	service.CreateUser(user)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "User created successfully",
	})
}