// Webhook Dispatcher: accepts events and fans them out to subscribed URLs,
// retrying failed deliveries with backoff (max 5 attempts).
//
// @title        Webhook Dispatcher API
// @version      1.0
// @description  Receives events (e.g. "payment.success") and delivers them to every URL subscribed to that event type, retrying failures with backoff.
// @BasePath     /
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "webhook-dispatcher/docs"

	"webhook-dispatcher/internal/handler"
	"webhook-dispatcher/internal/repository"
	"webhook-dispatcher/internal/service"
	"webhook-dispatcher/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:1488@localhost:5432/postgres?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer pool.Close()

	if err := runMigrations(ctx, pool); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	subRepo := repository.NewSubscriptionRepository(pool)
	delRepo := repository.NewDeliveryRepository(pool)

	subService := service.NewSubscriptionService(subRepo)
	dispatcher := service.NewDispatcher(subRepo, delRepo)

	go dispatcher.Worker().Run(ctx)

	subHandler := handler.NewSubscriptionHandler(subService)
	eventHandler := handler.NewEventHandler(dispatcher)
	deliveryHandler := handler.NewDeliveryHandler(dispatcher)

	router := gin.Default()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.POST("/subscriptions", subHandler.Create)
	router.GET("/subscriptions", subHandler.List)
	router.DELETE("/subscriptions/:id", subHandler.Delete)

	router.POST("/events", eventHandler.Create)

	router.GET("/deliveries/:event_id", deliveryHandler.Get)

	srv := &http.Server{
		Addr:    ":" + port(),
		Handler: router,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

// runMigrations applies every embedded *.up.sql file, in filename order.
// It's a deliberately small stand-in for a tool like golang-migrate — this
// project doesn't need more than "run these .sql files once, in order".
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, f := range files {
		content, err := migrations.FS.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return err
		}
		log.Printf("applied migration %s", f)
	}
	return nil
}
