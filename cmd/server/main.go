package main

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cache"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/Prayas-35/AgeLens/config"
	"github.com/Prayas-35/AgeLens/db/migrations"
	"github.com/Prayas-35/AgeLens/internal/handler"
	"github.com/Prayas-35/AgeLens/internal/logger"
	"github.com/Prayas-35/AgeLens/internal/repository"
	"github.com/Prayas-35/AgeLens/internal/routes"
	"github.com/Prayas-35/AgeLens/internal/service"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Initialize logger
	logger.InitLogger()
	defer func() {
		_ = logger.Log.Sync()
	}()

	logger.Info("Starting server in " + cfg.AppEnv + " mode")

	// 3. Connect to Database
	dbCtx, dbCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer dbCancel()

	logger.Info("Connecting to PostgreSQL...")
	dbPool, err := pgxpool.New(dbCtx, cfg.DBDSN)
	if err != nil {
		logger.Fatal("Unable to connect to database", zap.Error(err))
	}
	defer dbPool.Close()

	// Ping the DB to make sure connection is established
	err = dbPool.Ping(dbCtx)
	if err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}
	logger.Info("Successfully connected to PostgreSQL")

	// 4. Run Migrations
	err = runMigrations(context.Background(), dbPool)
	if err != nil {
		logger.Fatal("Failed to run database migrations", zap.Error(err))
	}
	logger.Info("Database migrations completed successfully")

	// 5. Initialize Layers
	userRepo := repository.NewUserRepository(dbPool)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	// 6. Initialize Fiber App
	app := fiber.New(fiber.Config{
		AppName: "AgeLens API",
	})

	app.Use(cache.New(cache.Config{
		Next: func(c fiber.Ctx) bool {
			// Don't cache if:
			// 1. Request has Authorization header (user-specific data)
			// 2. Request has noCache query param
			// 3. Request method is not GET
			if c.Get("Authorization") != "" {
				return true // Skip cache
			}
			if c.Query("noCache") == "true" {
				return true // Skip cache
			}
			if c.Method() != fiber.MethodGet {
				return true // Skip cache
			}
			return false
		},
		Expiration:   30 * time.Minute,
	}))

	// 7. Setup Router & Routes
	routes.SetupRoutes(app, userHandler)

	// 8. Start server
	logger.Info("Listening on port " + cfg.Port)
	if err := app.Listen(cfg.Port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}

		logger.Info("Running migration file: " + entry.Name())
		content, err := migrations.FS.ReadFile(entry.Name())
		if err != nil {
			return err
		}

		_, err = pool.Exec(ctx, string(content))
		if err != nil {
			return err
		}
	}
	return nil
}
