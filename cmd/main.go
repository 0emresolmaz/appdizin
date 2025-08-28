package main

import (
	"database/sql"
	"fmt"
	"log"
	handlers "uygulamadizini/internal/adapters/handlers"
	"uygulamadizini/internal/adapters/handlers/middleware"
	app "uygulamadizini/internal/app/services"

	postgreSQLRepo "uygulamadizini/internal/adapters/repository/postgresql"

	_ "uygulamadizini/internal/docs"
	"uygulamadizini/pkg/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/lib/pq"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

// @title           App Directory API
// @version         1.0
// @description     App Directory servisi için API dokümantasyonu
// @host            localhost:3000
// @BasePath        /api
// @schemes         http
func main() {
	cfg := config.LoadConfig()

	//Connect to PostgreSQL
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.PostgresHost, cfg.PostgresPort, cfg.PostgresUser, cfg.PostgresPass, cfg.PostgresDBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	appRepo := postgreSQLRepo.NewAppRepository(db)
	appService := app.NewAppService(appRepo)
	appController := handlers.NewAppHandler(appService)

	// Auth Service
	authService, err := app.NewAuthService(&config.Config{
		KeycloakRealm:      cfg.KeycloakRealm,
		KeycloakClientID:   cfg.KeycloakClientID,
		KeycloakAuthServer: cfg.KeycloakAuthServer,
		KeycloakSecret:     cfg.KeycloakSecret,
	})
	if err != nil {
		log.Fatal("failed to initialize auth service:", err)
	}
	authHandler := handlers.NewAuthHandler(authService)

	// Fiber App
	app := fiber.New()

	// Swagger route
	app.Get("/api/swagger/*", fiberSwagger.WrapHandler)

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:4200",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Origin, Content-Type",
		AllowCredentials: true,
	}))

	// Public route (no auth)
	app.Get("/public/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "pong",
		})
	})

	app.Post("/api/auth/refresh", authHandler.Refresh)
	app.Post("/api/auth/logout", authHandler.Logout)
	app.Get("/api/apps", appController.FindAll)
	app.Get("/api/apps/search", appController.FindByName)
	// Role-based route (only "SystemAdmin" role)
	app.Post("/api/apps", middleware.RoleMiddleware(authService, "SystemAdmin"), appController.Create)
	app.Put("/api/apps", middleware.RoleMiddleware(authService, "SystemAdmin"), appController.Update)
	app.Delete("/api/apps/:name", middleware.RoleMiddleware(authService, "SystemAdmin"), appController.Delete)
	log.Fatal(app.Listen(":3000"))
}
