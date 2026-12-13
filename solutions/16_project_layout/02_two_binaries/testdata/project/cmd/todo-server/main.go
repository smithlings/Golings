// Command todo-server serves the to-do list as JSON.
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/acme/todo/internal/store"
)

func main() {
	http.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(store.Items())
	})
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
