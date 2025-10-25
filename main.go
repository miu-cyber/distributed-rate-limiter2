package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"distributed-rate-limiter/limiter"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

func main() {
	// 初始化 Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	lim := limiter.NewRateLimiter(rdb, 100, 50) // 容量100，每秒增加50个token

	http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")
		if user == "" {
			user = "default"
		}
		if lim.AllowRequest(ctx, user) {
			fmt.Fprintf(w, "✅ Request allowed for user %s\n", user)
		} else {
			http.Error(w, "❌ Rate limit exceeded", http.StatusTooManyRequests)
		}
	})

	port := 8080
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		ReadHeaderTimeout: 3 * time.Second,
	}

	log.Printf("🚀 Server running on http://localhost:%d/api", port)
	log.Fatal(server.ListenAndServe())
}
