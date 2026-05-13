package repository

import (

	"github.com/nikhil6392/golang-backend/fundamentals/internal/model"
)

var users = []model.User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
	
}

func GetAllUsers() []model.User {
	return users
}

func GetUserByID(id int) *model.User {
	for _, user := range users {
		if user.ID == id {
			return &user
		}
	}
	return nil
}


func CreateUser(user model.User) {
	users = append(users, user)
}