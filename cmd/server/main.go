package main

import (
	"context"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GowriChandanaPB/go-user-api/internal/logger"
	"github.com/GowriChandanaPB/go-user-api/internal/middleware"
	"github.com/GowriChandanaPB/go-user-api/internal/repository"
	"github.com/GowriChandanaPB/go-user-api/internal/routes"
	"github.com/GowriChandanaPB/go-user-api/internal/service"
)

func main() {
	logg := logger.New()
	defer logg.Sync()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)

	app := fiber.New()
	app.Use(middleware.RequestID())
	routes.SetupUserRoutes(app, userService)
	log.Fatal(app.Listen(":8080"))
}
