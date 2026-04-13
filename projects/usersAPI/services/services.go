package services

import (
	"fmt"
	"usersapi/models"
)

func AddUser(u models.User) (models.User, error) {
	if u.Name == "" {
		u.Name = "unknown"
	}
	if u.Age < 0 {
		return models.User{}, fmt.Errorf("Возраст не может быть отрицательным")
	}
	models.Users = append(models.Users, u)
	return u, nil
}

func GetUserById(id int) (models.User, error) {
	if id < 0 || id >= len(models.Users) {
		return models.User{}, fmt.Errorf("ID вне диапазона")
	}
	return models.Users[id], nil
}

func GetAllUsers() []models.User {
	if len(models.Users) == 0 {
		return []models.User{}
	}
	return models.Users
}

func DeleteUserById(id int) error {
	if id < 0 || id >= len(models.Users) {
		return fmt.Errorf("ID вне диапазона")
	}
	models.Users = append(models.Users[:id], models.Users[id+1:]...)
	return nil
}

func UpdateUserById(u models.User, id int) (models.User, error) {
	if id < 0 || id >= len(models.Users) {
		return models.User{}, fmt.Errorf("ID вне диапазона")
	}
	if u.Age < 0 {
		return models.User{}, fmt.Errorf("Возраст не может быть отрицательным")
	}
	if u.Name == "" {
		u.Name = models.Users[id].Name
	}
	if u.Age == 0 {
		u.Age = models.Users[id].Age
	}
	models.Users[id] = u
	return models.Users[id], nil
}
