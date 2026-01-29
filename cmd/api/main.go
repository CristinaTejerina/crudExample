package main

import (
	httpadapter "crudExample/internal/adapters/httpadapter"
	"crudExample/internal/adapters/repository"
	"crudExample/internal/application"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	repo := repository.NewUserRepositoryMemory()
	service := application.NewUserService(repo)
	handler := httpadapter.NewUserHTTPHandler(service)

	r := gin.Default()
	handler.RegisterRouters(r)

	log.Println("listening on :8080")
	log.Fatal(r.Run(":8080"))
}
