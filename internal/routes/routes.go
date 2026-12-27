package routes

import (
	"os"

	"github.com/bn-lima/goBlog/internal/handler"
	"github.com/bn-lima/goBlog/internal/repository"
	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Setup(app *fiber.App, pool *pgxpool.Pool, redisClient *redis.Client) {

	userRepository := repository.UserRepository{
		Pool: pool,
	}

	UserHandler := handler.UserHandler{
		UserRepository: &userRepository,
		RedisClient:    redisClient,
	}

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("main page")
	})

	middleware := jwtware.New(jwtware.Config{

		SigningKey: jwtware.SigningKey{
			Key: []byte(os.Getenv("JWT_SECRET")),
		},

		SuccessHandler: func(c fiber.Ctx) error {
			token := jwtware.FromContext(c)

			claims, ok := token.Claims.(jwt.MapClaims)

			if !ok || claims["token_type"] != "access_token" {
				return fiber.ErrUnauthorized
			}
			return c.Next()
		},
	})

	mainGroup := app.Group("/api/v1")
	authGroup := mainGroup.Group("/auth")

	authGroup.Post("/register", UserHandler.RegisterUser)
	authGroup.Post("/login", UserHandler.LoginUser)
	authGroup.Post("/refresh", UserHandler.Refresh)
	authGroup.Post("/logout", middleware, UserHandler.RevokeRefreshToken)
	authGroup.Get("/is-authenticated", middleware, UserHandler.IsAuthenticated)

	BlogRepository := repository.BlogRepository{
		Pool: pool,
	}

	BlogHandler := handler.BlogHandler{
		BlogRepository: &BlogRepository,
	}

	blogGroup := mainGroup.Group("/blog")

	blogGroup.Post("/create", middleware, BlogHandler.CreateBlog)
	blogGroup.Get("/list", BlogHandler.BlogsList)
	blogGroup.Get("/:id/detail", BlogHandler.BlogDetail)
	blogGroup.Delete("/:id/delete", middleware, BlogHandler.DeleteBlog)

}
