package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"

	"fiber-auth-neon-cube/database"
	"fiber-auth-neon-cube/handlers"
)

func main() {
	database.Connect()

	engine := html.New("./templates", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(logger.New())

	store := session.New()
	authHandler := handlers.NewAuthHandler(store)

	// Routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/auth")
	})

	// Single auth page with rotating cube
	app.Get("/auth", authHandler.ShowAuth)
	app.Post("/login", authHandler.Login)
	app.Post("/register", authHandler.Register)

	app.Get("/dashboard", authHandler.Dashboard)
	app.Post("/logout", authHandler.Logout)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("🎲 Neon Cube Auth running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
