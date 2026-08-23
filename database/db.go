package database

import (
	"context"
	"crypto/tls"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

var DB *pgx.Conn

func ConnectDB() {

	conn, err := pgx.Connect(
		context.Background(),
		os.Getenv("DB_URL"),
	)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	DB = conn

	log.Println("connected to database")
}

var RedisDB *redis.Client

func ConnectRedis() error {
	useTLS, err := strconv.ParseBool(os.Getenv("REDIS_TLS"))
	if err != nil {
		return err
	}

	RedisDB = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
		TLSConfig: func() *tls.Config {
			if useTLS {
				return &tls.Config{}
			}
			return nil
		}(),
	})
	
	return RedisDB.Ping(context.Background()).Err()
}
