package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/uusuri/Ucalen/backend/subscriptions/internal/infrastructure/config"
	"github.com/uusuri/Ucalen/backend/subscriptions/internal/infrastructure/database"
	"github.com/xlab/closer"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println(err)
	}
}

func main() {
	defer closer.Close()
	closer.Bind(cleanup)

	url, exists := os.LookupEnv("DATABASE_URL")

	if !exists {
		log.Fatal("THERE IS NO DATABASE_URL IN YOUR SHITTY ENV FILE, OKAY?")
	}

	if url == "" {
		log.Fatal("DATABASE_URL is empty, fucker!")
	}

	config, err := config.SetupConnectionPoolConfig(url)

	if err != nil {
		log.Fatal("SOME SHIT JUST HAPPENED BRO! I CAN'T SETUP YOUR CONNECTION POOL. CHECK YOUR CONFIG!!!", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := database.NewPostgres(ctx, config)

	if err != nil {
		log.Fatal("YOUR POSTGRES SMELLS LIKE SHIT! I DON'T WANT TO WORK WITH THIS", err)
	}

	closer.Bind(pool.Close)
	closer.Hold()
}

func cleanup() {
	fmt.Println("Hang on, bitch! Now I have to clean up all of your's shit!")
	fmt.Println("Done, fucker")
}
