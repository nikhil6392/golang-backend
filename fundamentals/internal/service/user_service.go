package service

import (
	"github.com/nikhil6392/golang-backend/fundamentals/internal/model"
	"github.com/nikhil6392/golang-backend/fundamentals/internal/repository"
)

func GetUsers()	[]model.User {
	return repository.GetAllUsers()
}