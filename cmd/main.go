package main

import (
	"fmt"
	_ "github/CRUD/cmd/docs"
	"github/CRUD/internal/db/postgres"
	"github/CRUD/internal/logger"
	"github/CRUD/internal/repository"
	"github/CRUD/internal/service"
	"github/CRUD/internal/transport"
	"log"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Subscriptions API
// @version         1.0
// @description     API для управления подписками.
// @host            localhost:8080
// @BasePath        /
func main() {
	if err := logger.SetupLogger(".conf.env"); err != nil {
		log.Fatal(err)
	}

	cfg, err := postgres.NewConfig(".env")
	if err != nil {
		log.Fatalf("err: %s\n", err)
	}

	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.USER,
		cfg.PASSWORD,
		cfg.DB_HOST,
		cfg.DB_PORT,
		cfg.DB_NAME,
	)

	m, err := migrate.New("file://tools/migrate/migrations", databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
	version, dirty, err := m.Version()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Applied migration: %d, Dirty: %t\n", version, dirty)

	db, err := postgres.NewConn(cfg)
	if err != nil {
		log.Fatalf("conn: %s", err)
	}
	defer db.Close()

	subscriptionRepo := repository.NewSubscriptionRepo(db)
	subscriptionService := service.NewSubscription(subscriptionRepo)
	handler := transport.NewHandler(subscriptionService)

	r := handler.InitRouter()

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
		AllowedHeaders:   []string{"*"},
	})

	addr := ":8080"
	fmt.Printf("Server running on %s\n", addr)
	if err := http.ListenAndServe(addr, c.Handler(r)); err != nil {
		log.Fatal(err)
	}
}
