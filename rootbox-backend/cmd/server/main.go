package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/database"
	"github.com/alfanzaid/rootbox-backend/internal/handlers"
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/routes"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/pkg/mailer"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/alfanzaid/rootbox-backend/pkg/webdav"
	_ "github.com/alfanzaid/rootbox-backend/docs/swagger"
	"github.com/gofiber/fiber/v2"
	fibercors "github.com/gofiber/fiber/v2/middleware/cors"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	fiberreqid "github.com/gofiber/fiber/v2/middleware/requestid"
	swagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

var version = "0.5.0-dev"

// @title           RootBox API
// @version         0.5.0
// @description     Self-hosted cloud storage backend, similar to Nextcloud.
// @description     Supports authentication, file management, sharing, search, and admin panel.
//
// @contact.name    RootBox Team
// @contact.email   noreply@rootbox.local
//
// @license.name    TBD
//
// @host            localhost:8080
// @BasePath        /api/v1
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer {access_token}"
func main() {
	// 1. Config & logger
	cfg, err := config.Load()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}
	if err := utils.InitLogger(cfg.Logger.Level, cfg.Logger.Format); err != nil {
		panic("failed to init logger: " + err.Error())
	}
	defer utils.SyncLogger()

	logger := utils.Logger()
	logger.Info("starting application",
		zap.String("name", cfg.App.Name),
		zap.String("version", version),
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	// 2. Database
	dbCtx, dbCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer dbCancel()
	db, err := database.Connect(dbCtx, cfg.DB)
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}
	defer db.Close()

	// 3. Storage
	storageBackend, err := storage.New(cfg.Storage.Path)
	if err != nil {
		logger.Fatal("failed to init storage", zap.Error(err))
	}
	logger.Info("storage initialized", zap.String("root", storageBackend.Root()))

	// FFmpeg detection (untuk video thumbnail)
	if services.HasFFmpeg() {
		logger.Info("ffmpeg detected — video thumbnails enabled")
	} else {
		logger.Warn("ffmpeg NOT found in PATH — video thumbnails will be skipped")
	}

	// 4. Repositories
	userRepo := repositories.NewUserRepository(db.Pool)
	emailTokenRepo := repositories.NewEmailVerificationRepository(db.Pool)
	resetTokenRepo := repositories.NewPasswordResetRepository(db.Pool)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(db.Pool)
	activityRepo := repositories.NewActivityRepository(db.Pool)
	folderRepo := repositories.NewFolderRepository(db.Pool)
	fileRepo := repositories.NewFileRepository(db.Pool)
	uploadSessionRepo := repositories.NewUploadSessionRepository(db.Pool)
	shareRepo := repositories.NewShareRepository(db.Pool)
	settingsRepo := repositories.NewSettingsRepository(db.Pool)
	twofaRepo := repositories.NewTwoFARepository(db.Pool)

	// 5. Mailer & JWT
	mailerSvc := mailer.New(cfg.Mail.SendGridAPIKey, cfg.Mail.FromEmail, cfg.Mail.FromName)
	jwtMgr := utils.NewJWTManager(
		cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry, cfg.App.Name,
	)

	// 6. Services
	authSvc := services.NewAuthService(
		cfg, userRepo, emailTokenRepo, resetTokenRepo, refreshTokenRepo, activityRepo,
		mailerSvc, jwtMgr, nil, // 2FA di-set setelah twofaSvc dibuat
	)
	twofaSvc := services.NewTwoFAService(cfg, twofaRepo, userRepo)
	authSvc.SetTwoFA(twofaSvc)
	userSvc := services.NewUserService(
		cfg, userRepo, emailTokenRepo, refreshTokenRepo, activityRepo, mailerSvc, storageBackend,
	)
	folderSvc := services.NewFolderService(folderRepo, fileRepo)
	thumbSvc := services.NewThumbnailService(storageBackend, fileRepo)
	fileSvc := services.NewFileService(cfg, fileRepo, folderRepo, storageBackend, thumbSvc)
	uploadSvc := services.NewUploadService(
		cfg, uploadSessionRepo, fileRepo, folderRepo, storageBackend, thumbSvc,
	)
	shareSvc := services.NewShareService(cfg, shareRepo, fileRepo, folderRepo, userRepo)
	trashSvc := services.NewTrashService(cfg, fileRepo, storageBackend)
	searchSvc := services.NewSearchService(fileRepo)
	settingsSvc := services.NewSettingsService(settingsRepo)
	if err := settingsSvc.Load(dbCtx); err != nil {
		logger.Warn("failed to load settings cache", zap.Error(err))
	}
	analyticsSvc := services.NewAnalyticsService(db.Pool, userRepo)
	adminSvc := services.NewAdminService(
		cfg, userRepo, fileRepo, resetTokenRepo, refreshTokenRepo, activityRepo,
		storageBackend, mailerSvc,
	)

	// 7. Scheduler
	scheduler := services.NewScheduler(
		trashSvc, emailTokenRepo, resetTokenRepo, refreshTokenRepo, uploadSessionRepo, storageBackend,
	)
	if err := scheduler.Start(); err != nil {
		logger.Fatal("failed to start scheduler", zap.Error(err))
	}
	defer scheduler.Stop()

	// 8. Handlers
	h := &routes.Handlers{
		Health: handlers.NewHealthHandler(db, version),
		Auth:   handlers.NewAuthHandler(authSvc),
		User:   handlers.NewUserHandler(userSvc),
		Folder: handlers.NewFolderHandler(folderSvc),
		File:   handlers.NewFileHandler(fileSvc, uploadSvc),
		Upload: handlers.NewUploadHandler(uploadSvc),
		Share:  handlers.NewShareHandler(shareSvc, fileSvc, cfg.App.FrontendURL),
		Trash:  handlers.NewTrashHandler(trashSvc),
		Search: handlers.NewSearchHandler(searchSvc),
		Admin:  handlers.NewAdminHandler(adminSvc, analyticsSvc, settingsSvc),
		TwoFA:  handlers.NewTwoFAHandler(twofaSvc, userSvc),
	}

	// 9. Fiber app
	app := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		ErrorHandler:          middleware.ErrorHandler,
		DisableStartupMessage: true,
		BodyLimit:             int(cfg.Storage.MaxFileSize),
		ReadTimeout:           60 * time.Second,
		WriteTimeout:          60 * time.Second,
		IdleTimeout:           120 * time.Second,
		StreamRequestBody:     true,
	})

	app.Use(fiberrecover.New())
	app.Use(fiberreqid.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(fibercors.New(fibercors.Config{
		AllowOrigins:     cfg.App.FrontendURL,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID,X-Share-Password",
		AllowCredentials: true,
		MaxAge:           300,
	}))
	app.Use(middleware.RequestLogger())
	app.Use(middleware.GeneralRateLimit(cfg.Limit.General))

	// Swagger UI di /docs/* (kecuali production maintenance)
	app.Get("/docs/*", swagger.WrapHandler)

	// 10. Routes
	routes.Setup(app, h, jwtMgr)

	// WebDAV (auth via Basic Auth, terpisah dari API JWT)
	webdavHandler := webdav.NewHandler(userRepo, fileRepo, folderRepo, storageBackend)
	app.All("/webdav", webdavHandler.Serve)
	app.All("/webdav/*", webdavHandler.Serve)

	// 11. Start
	go func() {
		addr := ":" + cfg.App.Port
		logger.Info("server listening", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server failed to start", zap.Error(err))
		}
	}()

	// 12. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutdown signal received, stopping server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	logger.Info("server stopped gracefully")
}
