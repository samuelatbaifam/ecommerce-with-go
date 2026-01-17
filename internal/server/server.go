package server

import (
	"log"
	"net/http"
)

func Start() {
	r := NewRouter()

	log.Println("Server started on port 8080")

	http.ListenAndServe(":8080", r)
}
