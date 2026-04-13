package main

import (
	"log"
	"net/http"
	"usersapi/handlers"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	r.Get("/users", handlers.GetUsers)
	r.Get("/users/{id}", handlers.GetUserById)
	r.Post("/users", handlers.PostUser)
	r.Delete("/users/{id}", handlers.DeleteUser)
	r.Put("/users/{id}", handlers.UpdateUser)

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
