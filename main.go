package main

import (
	"fmt"
	"log"
	"profile-service/application/usecases"
	"profile-service/delivery/http"
	"profile-service/delivery/http/handlers"
	"profile-service/infrastructure/repositories"
)

func main() {
	sources := repositories.GlobalRegistry.GetAll()

	getProfileUseCase := usecases.NewGetProfileUseCase(sources)

	profileHandler := handlers.NewProfileHandler(getProfileUseCase)

	server := http.NewServer(profileHandler)
	server.SetupRoutes()

	fmt.Println("Server starting on :8080")
	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
