package config

import (
	"context"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

//@config:redis-begin
func InitRedis() *redis.Client {
	// Get Redis address from environment variable, with a default for local dev
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
		log.Println("REDIS_ADDR not set, using default 'localhost:6379'")
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword, // no password set if empty
		DB:       0,             // use default DB
	})

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("❌ Failed to connect to Redis: %v", err)
	}

	log.Println("✅ Redis connected successfully")
	return client
}
//@config:redis-end
