package main

import (
	"log"
	"net/http"

	httpadapter "crudExample/internal/adapters/httpadapter"
	"crudExample/internal/adapters/repository"
	"crudExample/internal/application"
)

func main() {
	repo := repository.NewUserRepositoryMemory()
	service := application.NewUserService(repo)
	handler := httpadapter.NewUserHTTPHandler(service)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler.Routes()))
}
