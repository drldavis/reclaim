package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/drldavis/reclaim/internal/gotenberg"
	"github.com/drldavis/reclaim/internal/handler"
	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
	"github.com/lmittmann/tint"
)

func runMigrations(databaseURL string) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		slog.Error("failed to open db for migrations", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close migration db", "error", err)
		}
	}()

	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		slog.Error("failed to create migrate driver", "error", err)
		os.Exit(1)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://db/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		slog.Error("failed to create migrator", "error", err)
		os.Exit(1)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}

	slog.Info("migrations applied")
}

func registerPublicRoutes(e *echo.Echo) {
	e.GET("/health", handler.Health)
	e.GET("/privacy", handler.PrivacyPolicy)
	e.GET("/welcome", handler.Welcome)
}

func main() {
	// Load .env.local in dev (no-op if file doesn't exist)
	if err := godotenv.Load(".env.local"); err != nil && !os.IsNotExist(err) {
		slog.Warn("could not load .env.local", "error", err)
	}

	// Initialize Clerk SDK
	clerk.SetKey(os.Getenv("CLERK_SECRET_KEY"))

	// Structured logging: pretty colored output in dev, JSON in prod
	var logHandler slog.Handler
	if os.Getenv("APP_ENV") != "production" {
		logHandler = tint.NewHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelInfo,
			TimeFormat: "15:04:05",
		})
	} else {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}
	slog.SetDefault(slog.New(logHandler))

	// Auto-migrate in dev; prod migrations run via CI (task 8)
	if os.Getenv("APP_ENV") != "production" {
		runMigrations(os.Getenv("DATABASE_URL"))
	}

	// Connect database pool
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := store.New(pool)

	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(echomiddleware.RequestID())
	e.Use(echomiddleware.RequestLoggerWithConfig(echomiddleware.RequestLoggerConfig{
		LogStatus:    true,
		LogMethod:    true,
		LogURI:       true,
		LogLatency:   true,
		LogRequestID: true,
		LogError:     true,
		HandleError:  true,
		LogValuesFunc: func(c echo.Context, v echomiddleware.RequestLoggerValues) error {
			level := slog.LevelInfo
			attrs := []slog.Attr{
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("request_id", v.RequestID),
			}
			if v.Error != nil {
				level = slog.LevelError
				attrs = append(attrs, slog.Any("error", v.Error))
			}
			slog.LogAttrs(c.Request().Context(), level, "request", attrs...)
			return nil
		},
	}))
	e.Use(echomiddleware.Recover())

	// Unprotected routes
	registerPublicRoutes(e)

	// Protected routes — everything under /api/v1 requires a valid Clerk JWT
	api := e.Group("/api/v1")
	api.Use(middleware.Auth(queries))

	r2Client := objectstore.NewClient(objectstore.Config{
		Endpoint:        "https://" + os.Getenv("R2_ACCOUNT_ID") + ".r2.cloudflarestorage.com",
		AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		Bucket:          os.Getenv("R2_BUCKET_NAME"),
	})

	userHandler := handler.NewUserHandler(service.NewUserService(queries))
	api.GET("/me", userHandler.GetMe)
	api.PATCH("/me", userHandler.UpdateMe)

	jobService := service.NewJobService(queries, store.NewRoomMutationStore(pool), r2Client)
	jobHandler := handler.NewJobHandler(jobService)
	api.GET("/jobs", jobHandler.List)
	api.POST("/jobs", jobHandler.Create)
	api.GET("/jobs/:id", jobHandler.Get)
	api.PATCH("/jobs/:id", jobHandler.Update)
	api.PUT("/jobs/:jobId/water-category", jobHandler.UpdateWaterCategory)
	api.DELETE("/jobs/:id", jobHandler.Delete)

	humidityReadingsHandler := handler.NewHumidityReadingsHandler(
		service.NewHumidityReadingsService(queries, time.Now),
	)
	api.GET("/jobs/:jobId/humidity-readings", humidityReadingsHandler.Get)
	api.POST("/jobs/:jobId/humidity-readings", humidityReadingsHandler.CreateReading)
	api.PUT("/jobs/:jobId/humidity-readings/:readingId", humidityReadingsHandler.ReplaceReading)
	api.DELETE("/jobs/:jobId/humidity-readings/:readingId", humidityReadingsHandler.DeleteReading)

	moistureReadingsHandler := handler.NewMoistureReadingsHandler(
		service.NewMoistureReadingsService(store.NewRoomMoistureReadingsStore(pool), time.Now),
	)
	api.GET("/jobs/:jobId/rooms/:roomId/moisture-readings", moistureReadingsHandler.Get)
	api.PUT("/jobs/:jobId/rooms/:roomId/moisture-readings/:loggedDate", moistureReadingsHandler.ReplaceDay)
	api.DELETE("/jobs/:jobId/rooms/:roomId/moisture-readings/:loggedDate", moistureReadingsHandler.DeleteDay)

	lineItemHandler := handler.NewLineItemHandler(service.NewLineItemService(queries))
	api.GET("/jobs/:id/line-items", lineItemHandler.List)
	api.POST("/jobs/:id/line-items", lineItemHandler.Create)
	api.PUT("/line-items/:id/values/:roomId", lineItemHandler.UpdateValue)
	api.DELETE("/line-items/:id", lineItemHandler.Delete)

	gotenbergClient := gotenberg.NewClient(os.Getenv("GOTENBERG_URL"))
	jobReportHandler := handler.NewJobReportHandler(service.NewJobReportPublicationService(
		service.NewJobReportSnapshotComposer(pool, r2Client, time.Now),
		service.NewJobReportPDFService(r2Client, gotenbergClient),
		r2Client,
		store.NewJobReportPublicationStore(pool),
	))
	api.POST("/jobs/:jobId/job-report", jobReportHandler.Generate)
	api.GET("/jobs/:jobId/job-report", jobReportHandler.GetCurrent)

	imageHandler := handler.NewImageHandler(service.NewImageService(queries, r2Client))
	api.POST("/jobs/:jobId/images/presign", imageHandler.Presign)
	api.POST("/jobs/:jobId/images/:imageId/confirm", imageHandler.Confirm)
	api.DELETE("/jobs/:jobId/images/:imageId/pending", imageHandler.DiscardPending)
	api.GET("/jobs/:jobId/images", imageHandler.List)
	api.GET("/jobs/:jobId/job-report/status", imageHandler.JobReportStatus)
	api.DELETE("/images/:imageId", imageHandler.Delete)

	reconcileCtx, cancelReconciler := context.WithCancel(context.Background())
	reconcilerDone := make(chan struct{})
	imageReconciler := service.NewImageReconciler(queries, r2Client)
	go func() {
		defer close(reconcilerDone)
		imageReconciler.RunLoop(reconcileCtx, time.Hour)
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server in a goroutine
	go func() {
		slog.Info("starting server", "port", port)
		if err := e.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancelReconciler()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "err", err)
	}
	select {
	case <-reconcilerDone:
	case <-shutdownCtx.Done():
		slog.Warn("image reconciler did not stop before shutdown deadline")
	}
	slog.Info("server stopped")
}
