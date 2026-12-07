package main

import (
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/jwtauth/v5"
	"github.com/joshey40/database_aethervault/internal/api"
	"github.com/joshey40/database_aethervault/internal/config"
	"github.com/joshey40/database_aethervault/internal/db"
	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
	"github.com/joshey40/database_aethervault/internal/handler"
	"github.com/joshey40/database_aethervault/internal/logger"
	"github.com/joshey40/database_aethervault/internal/services"
	"github.com/joshey40/database_aethervault/internal/tests"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

//go:embed internal/db/migrations/*.sql
var embeddedMigrations embed.FS

func main() {
	// create main context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// load config
	config, err := config.LoadConf("config.yml")
	if err != nil {
		log.Fatalf("Loading config failed, error: %v", err)
	}

	// create and setup logger
	log := logger.CreateLogger(config)
	defer log.Sync()
	zap.ReplaceGlobals(log)
	zap.RedirectStdLog(log)

	zap.L().Info("Welcome to the AETHERVAULT server")
	zap.L().Info("Have fun building your decks and managing your collection")

	var dbpath string
	var jwtSecret string
	if config.Develop {
		// settings for developing
		zap.L().Debug("Using develop settings for db and jwt")
		if config.InMemory {
			dbpath = ":memory:"
		} else {
			dbpath = "./devdb/testdb.db"
		}
		jwtSecret = "LetsHaveAGoodTime"
	} else {
		// settings for production
		zap.L().Info("Using production settings")
		dbpath = config.DBPath
		if _, err := os.Stat(config.JWTPath); os.IsNotExist(err) {
			// if no prior jwt secret exists, create it and save it
			zap.L().Info("No prior jwt secret found, generating")
			jwtSecret = rand.Text()
			err = os.WriteFile(config.JWTPath, []byte(jwtSecret), 0644)
			if err != nil {
				zap.L().Fatal("could not write jwtsecret to file", zap.Error(err))
			}
		} else {
			// if it exists, load it
			zap.L().Info("Load jwt secret from file")
			secret, err := os.ReadFile(config.JWTPath)
			if err != nil {
				zap.L().Fatal("could not read jwtsecret from file", zap.Error(err))
			}
			jwtSecret = string(secret)
		}
	}

	// generate jokenAuth from secret
	tokenAuth := jwtauth.New("HS256", []byte(jwtSecret), nil)

	// create connection to database
	db, err := db.Open(ctx, dbpath)
	if err != nil {
		zap.L().Fatal("Creating db connection failed", zap.Error(err))
	}
	defer db.Close()

	// create sql queries based upon the connection pool
	queries := dbqueries.New(db)

	// create db layout
	goose.SetBaseFS(embeddedMigrations)
	err = goose.SetDialect("sqlite")
	if err != nil {
		zap.L().Fatal("Setting goose dialect failed", zap.Error(err))
	}
	err = goose.Up(db, "internal/db/migrations")
	if err != nil {
		zap.L().Fatal("Creating DB structure failed", zap.Error(err))
	}
	// err = db.Close()
	// if err != nil {
	// 	zap.L().Fatal("Closing the initial db connection failed", zap.Error(err))
	// }
	zap.L().Info("Initial DB structure created")

	// create services
	userService := services.NewUserService(queries, tokenAuth)
	syncService := services.NewSyncService(db, queries)

	// create handlers
	userHandler := handler.NewUserHandler(userService)
	syncHandler := handler.NewSyncHandler(syncService)

	// create middlewares
	middlewares := api.NewMiddlewares(userService)

	// creating  the router
	r := api.CreateRouter(config, userHandler, syncHandler, middlewares, tokenAuth)
	listenString := fmt.Sprintf("%s:%d", config.API.Host, config.API.Port)

	// creating the server
	server := http.Server{
		Addr:    listenString,
		Handler: r,
	}

	// starting the server
	go func() {
		zap.L().Info("Server started and listening", zap.String("Host", config.API.Host), zap.Int("Port", config.API.Port))
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.L().Fatal("server stopped for weird reason", zap.Error(err))
		}
	}()

	if config.Develop && config.DummyData {
		zap.L().Debug("Creating dummy data")
		dummyData := tests.DummyData{DB: db, Queries: queries}
		dummyData.CreateData()
	}

	<-ctx.Done()
	zap.L().Info("shutdown signal received")
	stop()

	exitCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	zap.L().Info("shutting down http server")
	err = server.Shutdown(exitCtx)
	if err != nil {
		log.Fatal("server could not be stopped gracefully", zap.Error(err))
	}
}
