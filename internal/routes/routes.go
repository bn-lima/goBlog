package routes

import (
	"os"

	"github.com/bn-lima/goBlog/internal/handler"
	"github.com/bn-lima/goBlog/internal/repository"
	jwtware "github.com/gofiber/contrib/v3/jwt"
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

	user := app.Group("/user")

	protectedUser := user.Group("/protected", jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{
			Key: []byte(os.Getenv("JWT_SECRET")),
		},
	}))

	user.Post("/register", UserHandler.RegisterUser)
	user.Post("/login", UserHandler.LoginUser)
	protectedUser.Get("/is-authenticated", UserHandler.IsAuthenticated)
}
