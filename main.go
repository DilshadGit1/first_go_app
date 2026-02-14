package main

import (
	"log"
	"net/http"

	"firstgolang/handler"
)

func main() {
	http.HandleFunc("/user", handler.HelloHandler)
	http.HandleFunc("/test", handler.HelloHandler2)
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
