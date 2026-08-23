package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/Shubham-rawat0/ratelimiter/database"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.ConnectDB()
	defer database.DB.Close(context.Background())

	if err := database.ConnectRedis(); err != nil {
		log.Fatal(err)
	}
	log.Println("connected to redis")

	defer database.RedisDB.Close()

	handler := NewHandler()
	router := http.NewServeMux()
	handler.registerRoutes(router)

	server := &http.Server{
		Handler: router,
		Addr:    ":8080",
	}
	
	fmt.Println("server starting at port 8080")
	log.Fatal(server.ListenAndServe())
}
