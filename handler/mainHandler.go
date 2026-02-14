package handler

import (
	"fmt"
	"net/http"
)

// HelloHandler responds with a simple greeting.
func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world!")
}

func HelloHandler2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world2!")
}
