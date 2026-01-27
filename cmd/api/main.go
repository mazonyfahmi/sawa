package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/adapters/http/router"
	ocr_adapter "github.com/sawaa/backend/internal/adapters/ocr"
	"github.com/sawaa/backend/internal/adapters/postgres"
	"github.com/sawaa/backend/internal/adapters/storage"
	"github.com/sawaa/backend/internal/application/auth"
	"github.com/sawaa/backend/internal/application/chat"
	"github.com/sawaa/backend/internal/application/order"
	"github.com/sawaa/backend/internal/application/payment"
	"github.com/sawaa/backend/internal/application/service"
	"github.com/sawaa/backend/internal/application/tracking"
	"github.com/sawaa/backend/internal/application/wallet"
	"github.com/sawaa/backend/internal/domain/ocr"
	"github.com/sawaa/backend/internal/infrastructure/config"
	"github.com/sawaa/backend/internal/infrastructure/scheduler"
)

func main() {
	// Setup logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if os.Getenv("ENV") != "production" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load configuration")
	}

	log.Info().
		Str("env", cfg.Env).
		Int("port", cfg.Server.Port).
		Msg("starting SAWAA API server")

	// Initialize database
	db, err := postgres.NewPool(context.Background(), cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	// Initialize S3 storage
	s3Client, err := storage.NewS3Client(cfg.S3)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize S3 client")
	}

	// Initialize repositories (use db.DB to get underlying *sql.DB)
	userRepo := postgres.NewUserRepository(db.DB)
	serviceRepo := postgres.NewServiceRepository(db.DB)
	orderRepo := postgres.NewOrderRepository(db.DB)
	paymentRepo := postgres.NewPaymentRepository(db.DB)
	walletRepo := postgres.NewWalletRepository(db.DB)
	trackingRepo := postgres.NewTrackingRepository(db.DB)
	chatRepo := postgres.NewChatRepository(db.DB)
	auditRepo := postgres.NewAuditRepository(db.DB)
	notificationRepo := postgres.NewNotificationRepository(db.DB)

	// Initialize application services
	authService := auth.NewService(userRepo, auditRepo, cfg.JWT)
	serviceService := service.NewService(serviceRepo, s3Client, auditRepo)
	orderService := order.NewService(orderRepo, serviceRepo, s3Client, auditRepo)
	paymentService := payment.NewService(paymentRepo, orderRepo, walletRepo, s3Client, auditRepo)
	walletService := wallet.NewService(walletRepo, orderRepo, auditRepo)
	trackingService := tracking.NewService(trackingRepo, orderRepo, auditRepo)
	chatService := chat.NewService(chatRepo, auditRepo)

	// Initialize scheduler
	jobScheduler := scheduler.New(cfg.Scheduler)
	jobScheduler.RegisterJobs(orderRepo, notificationRepo, auditRepo, *cfg)
	jobScheduler.Start()
	defer jobScheduler.Stop()

	// Initialize Gemini OCR Adapter (if key is present)
	var ocrProvider ocr.Provider
	if cfg.Gemini.APIKey != "" {
		ocrAdapter, err := ocr_adapter.NewGeminiAdapter(context.Background(), cfg.Gemini.APIKey)
		if err != nil {
			log.Error().Err(err).Msg("failed to initialize gemini adapter")
		} else {
			ocrProvider = ocrAdapter
			defer ocrAdapter.Close()
		}
	} else {
		log.Warn().Msg("GEMINI_API_KEY not set, OCR feature disabled")
	}

	// Setup router
	r := router.New(router.Config{
		AuthService:     authService,
		ServiceService:  serviceService,
		OrderService:    orderService,
		PaymentService:  paymentService,
		WalletService:   walletService,
		TrackingService: trackingService,
		ChatService:     chatService,
		OCRProvider:     ocrProvider,
		JWTConfig:       cfg.JWT,
		RateLimitConfig: cfg.RateLimit,
		CORSConfig:      cfg.CORS,
	})

	// Create server
	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	log.Info().Msgf("server started on %s", cfg.Server.Address())

	<-done
	log.Info().Msg("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server shutdown failed")
	}

	log.Info().Msg("server stopped")
}
