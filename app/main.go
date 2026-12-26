package main

import (
	"log"
	"net/http"

	"ddd/internal/repository/memory"
	"ddd/internal/rest"
	"ddd/repository"
)

func main() {
	repo := memory.NewBookRepo()
	svc := repository.NewServise(repo)
	handler := rest.NewBookHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /books", handler.Create)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
