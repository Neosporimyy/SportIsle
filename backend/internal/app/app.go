package app

import (
	"SGRS/internal/config"
	"SGRS/internal/middleware"
	"SGRS/internal/repository"
	"SGRS/internal/server"
	"SGRS/internal/service"
	"SGRS/internal/transport/rest"
	"SGRS/internal/workers"
	"SGRS/pkg/auth"
	"SGRS/pkg/cache"
	"SGRS/pkg/database"
	"SGRS/pkg/email"
	"SGRS/pkg/hash"
	"SGRS/pkg/logger"
	"SGRS/pkg/maps"
	"SGRS/pkg/oauth"
	"SGRS/pkg/storage"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ringsaturn/tzf"
)

func Run() {
	cfg, err := config.Load()
	if err != nil {
		logger.Errorf("Failed to load config:", err)
	}
	logger.Infof("Starting server in %s mode", cfg.Environment)

	db, err := database.New(cfg.Postgres)
	if err != nil {
		logger.Errorf("Failed to connect to database: %v", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("Database connected")

	if err := database.AddMigrations(db); err != nil {
		logger.Errorf("Failed to add migrations %v", err)
		os.Exit(1)
	}

	cache, err := cache.NewRedisCache(cfg.Cache.Address, cfg.Cache.Password, cfg.Cache.DB)
	if err != nil {
		logger.Error(err)
	}
	hasher := hash.NewArgon2Hasher()

	emailSender := email.NewSMTPSender(cfg.Email.SmtpHost, cfg.Email.SmtpPort, cfg.Email.SmtpUser, cfg.Email.SmtpPass, cfg.Email.FromEmail, cfg.Email.FromName)

	manager, err := auth.NewManager(cfg.Auth.SigningKey)
	if err != nil {
		logger.Error(err)

		return
	}
	middleware := middleware.NewAuthMiddleware(manager)

	oauthProvider := oauth.NewGoogleProvider(cfg.OAuth.GoogleClientId, cfg.OAuth.GoogleSecret, cfg.OAuth.GoogleRedirectURL)

	storageProvider, err := storage.NewYandexStorageProvider(cfg.FileStorage)
	if err != nil {
		logger.Warnf("Failed to initialize MinIO: %v", err)
		storageProvider = nil
	}

	logger.Infof("MinIO connected (bucket: %s)", cfg.FileStorage.Bucket)

	mapsProvider := maps.NewYandexProvider(cfg.Maps.YandexAPIKey)
	finder, err := tzf.NewDefaultFinder()
	if err != nil {
		logger.Error(err)
	}

	repos := repository.NewRepositories(db, cache)
	services := service.NewService(service.Deps{
		Repos:       repos,
		Hasher:      hasher,
		Manager:     *manager,
		OAuth:       oauthProvider,
		Storage:     storageProvider,
		Maps:        mapsProvider,
		Finder:      finder,
		EmailSender: emailSender,
		Cache:       cache,
	})
	handlers := rest.NewHandler(services, *middleware, *manager)

	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	defer cancelWorkers()

	w := workers.NewWorkers(db, repos, finder)
	w.Run(workerCtx)

	srv := server.NewServer(cfg.HTTP, handlers.Init())
	go func() {
		logger.Infof("Server started on port: %v", cfg.HTTP.Port)
		if err := srv.Run(); err != nil && err != http.ErrServerClosed {
			logger.Errorf("error occurred while running http server: %s\n", err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	logger.Info("Shutting down server...")

	const timeout = 15 * time.Second
	ctx, shutdown := context.WithTimeout(context.Background(), timeout)
	defer shutdown()

	if err := srv.Stop(ctx); err != nil {
		logger.Errorf("failed to stop server: %v", err)
		return
	}
	logger.Info("Server stopped gracefully")

}
