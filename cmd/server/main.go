package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	db "yourproject/db/sqlc" // <-- Added 'db ' alias here
	"yourproject/internal/handler"
	"yourproject/internal/logger"
	"yourproject/internal/middleware"
	"yourproject/internal/routes"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// 1. Initialize Zap Logger
	logger.InitLogger()
	defer logger.Sync()

	// 2. Connect to Database (Using pgx driver via standard library)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:password@localhost:5432/userdb?sslmode=disable"
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Log.Fatal("Unable to connect to database: " + err.Error())
	}
	defer conn.Close()

	queries := db.New(conn)

	// 3. Setup Validator
	validate := validator.New()

	// 4. Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName: "User API",
	})

	// Apply global middleware
	app.Use(middleware.RequestLogger())

	// 5. Setup Routes
	userHandler := handler.NewUserHandler(queries, validate)
	routes.SetupUserRoutes(app, userHandler)

	// 6. Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(app.Listen(fmt.Sprintf(":%s", port)))
}
