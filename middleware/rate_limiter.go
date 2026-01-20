package middleware

import (
	"log"
	"net"
	"net/http"

	"github.com/user/rate-limiter/storage"
)

func RateLimit(store *storage.MemoryStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Println(">>> RATE LIMITER MIDDLEWARE HIT <<<")

			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}

			bucket := store.GetBucket(host)

			if !bucket.Allow() {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("429 - Too Many Requests"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
