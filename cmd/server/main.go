package main

import (
	"log"
	"strconv"
	"subscription-service/docs"
	"subscription-service/internal/config"
	"subscription-service/internal/database"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
)

// @title Subscription Service API
// @version 1.0
// @description REST сервис для агрегации данных об онлайн-подписках пользователей
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.email support@subscription-service.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /
func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	repo := repository.NewSubscriptionRepository(db)
	svc := service.NewSubscriptionService(repo)
	subscriptionHandler := handler.NewSubscriptionHandler(svc)

	app := fiber.New()

	app.Use(logger.New())

	docs.SetupSwagger(app)
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")
	api.Post("/subscriptions", subscriptionHandler.CreateSubscription)
	api.Get("/subscriptions", subscriptionHandler.ListSubscriptions)
	api.Get("/subscriptions/:id", subscriptionHandler.GetSubscription)
	api.Put("/subscriptions/:id", subscriptionHandler.UpdateSubscription)
	api.Delete("/subscriptions/:id", subscriptionHandler.DeleteSubscription)
	api.Get("/subscriptions/user/:user_id", subscriptionHandler.GetUserSubscriptions)
	api.Post("/subscriptions/total-cost", subscriptionHandler.CalculateTotalCost)

	log.Printf("Server starting on port %d", cfg.Server.Port)
	if err := app.Listen(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
