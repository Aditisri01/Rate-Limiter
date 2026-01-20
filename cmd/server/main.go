package main

import (
	"log"
	"net/http"

	"github.com/user/rate-limiter/middleware"
	"github.com/user/rate-limiter/storage"
)

func main() {
	store := storage.NewMemoryStore()

	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Request allowed"))
	})

	// ✅ APPLY middleware HERE
	handler := middleware.RateLimit(store)(mux)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
