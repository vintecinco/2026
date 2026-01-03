package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	log.Println("Create a webserver")
	r := mux.NewRouter()

	r.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("World"))
	}).Methods("GET")

	log.Println("Servidor rodando em :8080")
	http.ListenAndServe(":8080", r)
}
