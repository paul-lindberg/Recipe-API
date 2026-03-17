package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/SuperNinjaFat/Recipe-API/lib/config"
	"github.com/SuperNinjaFat/Recipe-API/lib/db"
	"github.com/SuperNinjaFat/Recipe-API/lib/logging"
	"github.com/SuperNinjaFat/Recipe-API/lib/routes"
	"github.com/kardianos/service"

	"github.com/gin-gonic/gin"
)

// Running this in a github.com/kardianos/service goroutine so we can gracefully handle errors and shutdown signals, all supporting terminal and multi-platform service
// github.com/kardianos/service handles signals for us. Otherwise we'd use os.signal library to establish a signal ctx and stop based on that.

type program struct {
	srv *http.Server
}

var port string

func initServer(p *program) error {
	// Set up handler with http.Server object
	handler := gin.Default()
	routes.SetUpResources(handler)

	port := ":" + config.SetFromOptionalEnv("port", "RECIPEAPI_PORT", "8080")

	p.srv = &http.Server{
		Addr:    port,
		Handler: handler,
	}

	// start server via goroutine
	go func() {
		if err := p.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("p srv ListenAndServe encountered a fatal error: %s", err)
		}
	}()

	return nil
}

func setUpMigrations() {
	migrationsPath := config.SetFromOptionalEnv("migration files folder path", "RECIPEAPI_MIGRATIONS_MIGRATIONSPATH", "migrations")
	db.HandleMigrations(&db.MigrationConfig{
		SchemaName:     db.SchemaName,
		MigrationsPath: migrationsPath,
	})
}

func (p *program) Stop(s service.Service) error {
	// Perform a timeout (using context.WithTimeout in the background with context.Background) in case any request hangs
	// # TODO: Add config option to set the length of the timeout.
	ctx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)
	// Then defer to cancel it if we don't actually do it before we return with a shutdown.
	// Otherwise the request would hang forever.
	defer cancelFunc()
	// shut down the service when timeout is up with context
	return p.srv.Shutdown(ctx)
}

func (p *program) Start(s service.Service) error {
	log.Println("Starting Recipe API...")
	config.LoadEnvFile()
	logging.InitLogger()
	db.InitializeDBConnection()
	db.CreateSchema()
	setUpMigrations()
	return initServer(p)
}

func main() {
	// configure kardianos service
	svcConfig := &service.Config{
		Name:        "RecipeAPI",
		DisplayName: "Recipe API Service",
		Description: "A Recipe API Service",
	}
	prg := &program{}
	s, err := service.New(prg, svcConfig)
	if err != nil {
		log.Fatalf("service New encountered a fatal error: %s", err)
	}

	// handle kardianos service arg
	// Pass one argument onto service.Control when we have an argument supplied
	if len(os.Args) > 1 {
		err := service.Control(s, os.Args[1])
		if err != nil {
			log.Fatalf("service Control encountered a fatal error: %s", err)
		}
		return
	}

	// run kardianos service
	if err := s.Run(); err != nil {
		log.Fatalf("s Run encountered a fatal error: %s", err)
	}
}
