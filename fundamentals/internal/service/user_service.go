package service

import (
	"github.com/nikhil6392/golang-backend/fundamentals/internal/model"
	"github.com/nikhil6392/golang-backend/fundamentals/internal/repository"
)

func GetUsers()	[]model.User {
	return repository.GetAllUsers()
}

func GetUser(id int) *model.User {
	return repository.GetUserByID(id)
}

func CreateUser(user model.User) {
	repository.CreateUser(user)
}