package handler

import (
	"encoding/json"
	"net/http"

	"github.com/nikhil6392/golang-backend/fundamentals/internal/service"
)

func GetUsers(w http.ResponseWriter, r *http.Request){
	users := service.GetUsers()

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(users)
}