package handlers

import (
	"encoding/json"
	"net/http"
	"usersapi/models"
	"usersapi/services"
	"usersapi/utils"

	"github.com/go-chi/chi/v5"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	allUsers := services.GetAllUsers()
	writeJSON(w, http.StatusOK, allUsers)
}

func GetUserById(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, ok := utils.ParseQuery(idStr)
	if !ok {
		writeError(w, http.StatusBadRequest, "Ошибка парсинга")
		return
	}

	userById, err := services.GetUserById(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, userById)
}

func PostUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Ошибка JSON")
		return
	}

	addedUser, err := services.AddUser(user)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, addedUser)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, ok := utils.ParseQuery(idStr)
	if !ok {
		writeError(w, http.StatusBadRequest, "Ошибка парсинга")
		return
	}

	err := services.DeleteUserById(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, ok := utils.ParseQuery(idStr)
	if !ok {
		writeError(w, http.StatusBadRequest, "Ошибка парсинга")
		return
	}

	defer r.Body.Close()

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Ошибка JSON")
		return
	}

	updatedUser, err := services.UpdateUserById(user, id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, updatedUser)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
