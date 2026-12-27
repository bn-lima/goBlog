package main

import (
	"log"

	"github.com/bn-lima/goBlog/internal/database"
	"github.com/bn-lima/goBlog/internal/routes"
	"github.com/gofiber/fiber/v3"
)

func main() {
	pool, err := database.NewPostgresPool()

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	migrationError := database.RunMigrations(pool)

	if migrationError != nil {
		log.Fatal(migrationError)
	}

	redisClient, err := database.CreateRedisClient()

	if err != nil {
		log.Fatal(err)
	}

	defer redisClient.Close()

	app := fiber.New()

	routes.Setup(app, pool, redisClient)

	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}
