package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"

	"github.com/sawaa/backend/internal/adapters/http/handlers"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/application/auth"
	"github.com/sawaa/backend/internal/application/chat"
	"github.com/sawaa/backend/internal/application/order"
	"github.com/sawaa/backend/internal/application/payment"
	"github.com/sawaa/backend/internal/application/service"
	"github.com/sawaa/backend/internal/application/tracking"
	"github.com/sawaa/backend/internal/application/wallet"
	"github.com/sawaa/backend/internal/domain/ocr"
	"github.com/sawaa/backend/internal/infrastructure/config"
)

// Config holds router dependencies
type Config struct {
	AuthService     *auth.Service
	ServiceService  *service.Service
	OrderService    *order.Service
	PaymentService  *payment.Service
	WalletService   *wallet.Service
	TrackingService *tracking.Service
	ChatService     *chat.Service
	OCRProvider     ocr.Provider // Interface injection
	JWTConfig       config.JWTConfig
	RateLimitConfig config.RateLimitConfig
	CORSConfig      config.CORSConfig
}

// New creates a new Chi router with all routes configured
func New(cfg Config) http.Handler {
	r := chi.NewRouter()

	// Base middleware stack
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.SecureHeaders)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSConfig.AllowedOrigins,
		AllowedMethods:   cfg.CORSConfig.AllowedMethods,
		AllowedHeaders:   cfg.CORSConfig.AllowedHeaders,
		ExposedHeaders:   cfg.CORSConfig.ExposedHeaders,
		AllowCredentials: cfg.CORSConfig.AllowCredentials,
		MaxAge:           cfg.CORSConfig.MaxAge,
	}))

	// Rate limiting
	r.Use(httprate.LimitByIP(cfg.RateLimitConfig.RequestsPerMinute, time.Minute))

	// Create handlers
	authHandler := handlers.NewAuthHandler(cfg.AuthService)
	serviceHandler := handlers.NewServiceHandler(cfg.ServiceService)
	orderHandler := handlers.NewOrderHandler(cfg.OrderService)
	paymentHandler := handlers.NewPaymentHandler(cfg.PaymentService)
	walletHandler := handlers.NewWalletHandler(cfg.WalletService)
	trackingHandler := handlers.NewTrackingHandler(cfg.TrackingService)
	chatHandler := handlers.NewChatHandler(cfg.ChatService)
	ocrHandler := handlers.NewOCRHandler(cfg.OCRProvider)

	// Auth middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg.AuthService, cfg.JWTConfig)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Metrics endpoint
	r.Get("/metrics", handlers.MetricsHandler())

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.RefreshToken)
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)

			// Auth (protected)
			r.Route("/auth", func(r chi.Router) {
				r.Post("/logout", authHandler.Logout)
				r.Get("/me", authHandler.Me)
			})

			// OCR (Protected)
			r.Post("/ocr/passport", ocrHandler.ExtractPassport)

			// Services (public list, admin CRUD)
			r.Route("/services", func(r chi.Router) {
				r.Get("/", serviceHandler.List)
				r.Get("/{id}", serviceHandler.GetByID)

				// Admin only
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware.RequireAdmin)
					r.Post("/", serviceHandler.Create)
					r.Put("/{id}", serviceHandler.Update)
					r.Delete("/{id}", serviceHandler.Delete)
					r.Post("/{id}/images", serviceHandler.UploadImage)
					r.Delete("/{id}/images/{imageId}", serviceHandler.DeleteImage)
				})
			})

			// Orders
			r.Route("/orders", func(r chi.Router) {
				r.Get("/", orderHandler.List)
				r.Post("/", orderHandler.Create)
				r.Get("/{id}", orderHandler.GetByID)
				r.Post("/{id}/submit", orderHandler.Submit)
				r.Get("/{id}/timeline", orderHandler.GetTimeline)

				// Document upload
				r.Post("/{id}/documents", orderHandler.UploadDocument)
				r.Get("/{id}/documents", orderHandler.ListDocuments)

				// Admin only
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware.RequireAdmin)
					r.Put("/{id}/status", orderHandler.UpdateStatus)
					r.Put("/{id}/admin-notes", orderHandler.UpdateAdminNotes)
				})
			})

			// Payments
			r.Route("/payments", func(r chi.Router) {
				// User uploads receipt
				r.Post("/receipts", paymentHandler.UploadReceipt)
				r.Get("/receipts/{id}", paymentHandler.GetReceipt)
				r.Get("/orders/{orderId}/receipts", paymentHandler.ListReceiptsByOrder)

				// Admin only
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware.RequireAdmin)
					r.Get("/receipts", paymentHandler.ListPendingReceipts)
					r.Post("/receipts/{id}/approve", paymentHandler.ApproveReceipt)
					r.Post("/receipts/{id}/reject", paymentHandler.RejectReceipt)
				})
			})

			// Wallet
			r.Route("/wallet", func(r chi.Router) {
				r.Get("/balance", walletHandler.GetBalance)
				r.Get("/transactions", walletHandler.ListTransactions)
				r.Post("/apply-to-order", walletHandler.ApplyToOrder)

				// Admin only
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware.RequireAdmin)
					r.Post("/refund", walletHandler.Refund)
					r.Post("/adjustment", walletHandler.CreateAdjustment)
				})
			})

			// Tracking templates (admin only)
			r.Route("/tracking", func(r chi.Router) {
				r.Use(authMiddleware.RequireAdmin)

				r.Get("/templates", trackingHandler.ListTemplates)
				r.Post("/templates", trackingHandler.CreateTemplate)
				r.Get("/templates/{id}", trackingHandler.GetTemplate)
				r.Post("/templates/{id}/version", trackingHandler.CreateNewVersion)
				r.Delete("/templates/{id}", trackingHandler.DeactivateTemplate)

				r.Post("/orders/{orderId}/apply-template", trackingHandler.ApplyTemplateToOrder)
				r.Put("/orders/{orderId}/steps/{stepId}", trackingHandler.UpdateStepStatus)
			})

			// Chat
			r.Route("/chat", func(r chi.Router) {
				r.Get("/threads", chatHandler.ListThreads)
				r.Post("/threads", chatHandler.CreateThread)
				r.Get("/threads/{id}", chatHandler.GetThread)
				r.Get("/threads/{id}/messages", chatHandler.ListMessages)
				r.Post("/threads/{id}/messages", chatHandler.SendMessage)
				r.Post("/threads/{id}/read", chatHandler.MarkAsRead)

				// Admin only
				r.Group(func(r chi.Router) {
					r.Use(authMiddleware.RequireAdmin)
					r.Get("/unread", chatHandler.ListUnreadThreads)
					r.Post("/threads/{id}/close", chatHandler.CloseThread)
					r.Post("/threads/{id}/reopen", chatHandler.ReopenThread)
				})
			})

			// Admin routes
			r.Route("/admin", func(r chi.Router) {
				r.Use(authMiddleware.RequireAdmin)

				r.Get("/users", authHandler.ListUsers)
				r.Get("/audit-logs", handlers.ListAuditLogs)
				r.Get("/dashboard", handlers.AdminDashboard)
			})
		})
	})

	return r
}
