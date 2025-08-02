package main

import (
	"EffectiveMobileSubscriptionTest/internal/config"
	"EffectiveMobileSubscriptionTest/internal/handler"
	"EffectiveMobileSubscriptionTest/internal/logger"
	"EffectiveMobileSubscriptionTest/internal/subRepository"
	postgres "EffectiveMobileSubscriptionTest/pkg/database"
	"context"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
)

// @title Subscription Management API
// @version 1.0
// @description API for managing user subscriptions with test user support
// @host localhost:8080
// @BasePath /
func main() {

	cfg, err := config.LoadConfigs("prod.yaml", "./configs")
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	zapLogger, err := logger.InitLogger(cfg)
	if err != nil {
		log.Fatalf("Error initializing logger: %v", err)
	}
	defer zapLogger.Sync()

	db, err := postgres.InitializeDatabase(context.Background(), &cfg.Postgres)
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

	if err := db.ApplyMigrations("./migrations"); err != nil {
		log.Fatalf("Error applying migrations: %v", err)
	}

	subRepository := subRepository.NewSubRepository(db.GetDB(), zapLogger)
	subHandler := handler.NewSubHandler(subRepository, zapLogger)

	router := chi.NewRouter()

	router.Post("/subscription/create", subHandler.CreateSubscriptionPOST)
	router.Get("/subscription/get", subHandler.SubscriptionGET)
	router.Patch("/subscription/update", subHandler.SubscriptionUPDATE)
	router.Delete("/subscription/delete", subHandler.SubscriptionDELETE)
	router.Get("/subscription/list", subHandler.SubscriptionListGET)
	router.Post("/subscription/cost", subHandler.SubscriptionCostPOST)

	router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("doc.json"),
	))

	log.Fatal(http.ListenAndServe(cfg.ServerPort, router))

}
