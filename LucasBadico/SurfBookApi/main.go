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

	r.HandleFunc("Hello", handler.HandlerHello).Methods("GET")

	r.HandleFunc("ping", handler.HandlerPing).Methods("POST")

	log.Println("Servidor rodando em :8080")
	http.ListenAndServe(":8080", r)
}
