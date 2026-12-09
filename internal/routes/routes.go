package routes

import (
	"github.com/bn-lima/goBlog/internal/handler"
	"github.com/bn-lima/goBlog/internal/repository"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(app *fiber.App, pool *pgxpool.Pool) {

	repository := repository.UserRepository{
		Pool: pool,
	}

	UserHandler := handler.UserHandler{
		UserRepository: &repository,
	}

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("main page")
	})

	app.Post("/user/register", UserHandler.RegisterUser)
	app.Post("/user/login", UserHandler.LoginUser)
}
