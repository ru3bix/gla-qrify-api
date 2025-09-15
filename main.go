package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/libkush/gla-qrify-api/middleware"
	"github.com/libkush/gla-qrify-api/routes"
	"github.com/libkush/gla-qrify-api/utils"
	"go.uber.org/zap"
)

func main() {
	// Parse command line flags
	healthFlag := flag.Bool("health", false, "Perform health check on /ping endpoint and exit")
	flag.Parse()

	// Handle health check flag
	if *healthFlag {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		utils.HealthCheck(port)
		return
	}

	// Initialize logger first
	err := utils.InitLogger()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer utils.SyncLogger()

	logger := utils.GetLogger()

	// Load environment variables
	err = utils.LoadEnv()
	if err != nil {
		logger.Warn("Warning: .env file not found")
	}

	// Get database URL from environment
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logger.Fatal("DATABASE_URL environment variable is required")
	}

	// Run database migrations
	logger.Info("Running database migrations...")
	err = utils.RunMigrations(databaseURL)
	if err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Connect to database with connection pool
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		logger.Fatal("Failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	// Test database connection
	err = pool.Ping(context.Background())
	if err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}

	r := gin.New()

	// Add ginzap middleware for request logging
	r.Use(ginzap.Ginzap(logger, time.RFC3339, true))
	r.Use(ginzap.RecoveryWithZap(logger, true))

	r.Use(cors.New(cors.Config{
		AllowOrigins:     utils.GetEnvAsSlice("CORS_ORIGINS", ",", []string{"*"}),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
	}))

	// Health check endpoint (no auth required)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Protected routes group with JWT middleware
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuthMiddleware())

	// Register entry routes
	routes.EntryRoutes(protected, pool)

	// Admin routes group with admin secret middleware
	admin := r.Group("/admin")
	admin.Use(middleware.AdminSecretMiddleware())

	// Register admin routes
	routes.AdminRoutes(admin, pool)

	// Log server startup
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	logger.Info("Starting server", zap.String("port", port))

	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
