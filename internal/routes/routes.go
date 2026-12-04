package routes

import (
	"github.com/bn-lima/goBlog/internal/handler"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(app *fiber.App, pool *pgxpool.Pool) {

	userHandler := handler.UserHandler{
		DB: pool,
	}

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("main page")
	})

	app.Post("/user/register", userHandler.RegisterUser)
}
