package main

import (
	"fmt"
	"go-api/database"
	"go-api/handler"
	"go-api/repository"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load() // по умолчанию ищет .env в корне
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := database.NewMySQL()

	if err != nil {
		log.Fatal(err)
	}

	petRepo := &repository.PetRepository{DB: db}
	petHandler := &handler.PetHandler{Repo: petRepo}

	userRepo := &repository.UserRepository{DB: db}
	userHandler := &handler.UserHandler{Repo: userRepo}

	http.HandleFunc("/api/pets", petHandler.HandlePets) // без слеша
	http.HandleFunc("/api/pets/", petHandler.HandlePet) // со слешем

	http.HandleFunc("/api/users", userHandler.HandleUsers) // без слеша
	http.HandleFunc("/api/users/", userHandler.HandleUser) // со слешем

	http.HandleFunc("/api/health", handler.Health)
	http.HandleFunc("/api/store-pet", petHandler.CreatePet)

	fmt.Println("[INFO] Server starts on 8080 port...")
	err = http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("[ERROR] Error starting the server:", err)
	}
}
