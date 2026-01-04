package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/vintecinco/2026/handler"
)

func main() {
	log.Println("Create a webserver")
	r := mux.NewRouter()

	h := handler.New()

	r.HandleFunc("Hello", h.Hello).Methods("GET")

	r.HandleFunc("ping", h.Ping).Methods("POST")

	log.Println("Servidor rodando em :8080")
	http.ListenAndServe(":8080", r)
}
