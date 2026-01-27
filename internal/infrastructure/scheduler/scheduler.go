package scheduler

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/notification"
	"github.com/sawaa/backend/internal/domain/order"
	"github.com/sawaa/backend/internal/infrastructure/config"
)

// Scheduler manages background jobs
type Scheduler struct {
	cron      *cron.Cron
	config    config.SchedulerConfig
	auditRepo audit.Repository
}

// New creates a new scheduler
func New(cfg config.SchedulerConfig) *Scheduler {
	return &Scheduler{
		cron:   cron.New(),
		config: cfg,
	}
}

// RegisterJobs registers all background jobs
func (s *Scheduler) RegisterJobs(orderRepo order.Repository, notifRepo notification.Repository, auditRepo audit.Repository, cfg config.Config) {
	s.auditRepo = auditRepo

	// Order expiration job - runs every 5 minutes
	if _, err := s.cron.AddFunc(s.config.ExpireOrdersCron, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		s.runOrderExpirationJob(ctx, orderRepo)
	}); err != nil {
		log.Fatal().Err(err).Msg("Failed to register order expiration job")
	}

	// Cleanup old data job - runs daily at 2 AM
	if _, err := s.cron.AddFunc(s.config.CleanupCron, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		s.runCleanupJob(ctx, notifRepo)
	}); err != nil {
		log.Fatal().Err(err).Msg("Failed to register cleanup job")
	}

	// Email notification worker - runs every minute
	if _, err := s.cron.AddFunc(s.config.NotificationsCron, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()
		s.runNotificationWorker(ctx, notifRepo, cfg.Email)
	}); err != nil {
		log.Fatal().Err(err).Msg("Failed to register notification worker job")
	}

	log.Info().Msg("Background jobs registered")
}

// Start starts the scheduler
func (s *Scheduler) Start() {
	s.cron.Start()
	log.Info().Msg("Scheduler started")
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Info().Msg("Scheduler stopped")
}

// runOrderExpirationJob expires orders past payment deadline
func (s *Scheduler) runOrderExpirationJob(ctx context.Context, orderRepo order.Repository) {
	log.Debug().Msg("Running order expiration job")

	expiredOrders, err := orderRepo.GetExpiredOrders(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get expired orders")
		return
	}

	stateMachine := order.NewStateMachine()

	for _, ord := range expiredOrders {
		o := ord // avoid closure issue
		if err := stateMachine.TransitionToExpired(&o); err != nil {
			log.Warn().Err(err).Str("order_id", o.ID.String()).Msg("Failed to expire order")
			continue
		}

		o.UpdatedAt = time.Now()
		if err := orderRepo.Update(ctx, &o); err != nil {
			log.Error().Err(err).Str("order_id", o.ID.String()).Msg("Failed to update expired order")
		} else {
			log.Info().Str("order_id", o.ID.String()).Msg("Order expired")
		}
	}

	if len(expiredOrders) > 0 {
		log.Info().Int("count", len(expiredOrders)).Msg("Expired orders processed")
	}
}

// runCleanupJob cleans up old data
func (s *Scheduler) runCleanupJob(ctx context.Context, notifRepo notification.Repository) {
	log.Debug().Msg("Running cleanup job")

	// Clean up old audit logs (older than 90 days)
	if s.auditRepo != nil {
		auditCutoff := time.Now().AddDate(0, 0, -90)
		deleted, err := s.auditRepo.DeleteOlderThan(ctx, auditCutoff)
		if err != nil {
			log.Error().Err(err).Msg("Failed to delete old audit logs")
		} else if deleted > 0 {
			log.Info().Int64("count", deleted).Msg("Deleted old audit logs")
		}
	}

	// Clean up old sent notifications (older than 30 days)
	notifCutoff := time.Now().AddDate(0, 0, -30)
	deleted, err := notifRepo.DeleteOlderThan(ctx, notifCutoff)
	if err != nil {
		log.Error().Err(err).Msg("Failed to delete old notifications")
	} else if deleted > 0 {
		log.Info().Int64("count", deleted).Msg("Deleted old notifications")
	}

	log.Debug().Msg("Cleanup job completed")
}

// runNotificationWorker sends pending notifications
func (s *Scheduler) runNotificationWorker(ctx context.Context, notifRepo notification.Repository, emailCfg config.EmailConfig) {
	log.Debug().Msg("Running notification worker")

	pending, err := notifRepo.GetPending(ctx, 10)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get pending notifications")
		return
	}

	for _, notif := range pending {
		n := notif // avoid closure issue
		if err := s.sendEmail(ctx, &n, emailCfg); err != nil {
			log.Error().Err(err).Str("notification_id", n.ID.String()).Msg("Failed to send notification")
			// Mark as failed after max retries
			if n.Retries >= 3 {
				n.Status = notification.StatusFailed
				now := time.Now()
				n.FailedAt = &now
			} else {
				n.Retries++
			}
		} else {
			n.Status = notification.StatusSent
			now := time.Now()
			n.SentAt = &now
			log.Info().Str("notification_id", n.ID.String()).Msg("Notification sent")
		}

		if err := notifRepo.Update(ctx, &n); err != nil {
			log.Error().Err(err).Str("notification_id", n.ID.String()).Msg("Failed to update notification status")
		}
	}
}

// sendEmail sends an email notification using SMTP
func (s *Scheduler) sendEmail(ctx context.Context, n *notification.Outbox, cfg config.EmailConfig) error {
	// Build email headers and body
	headers := make(map[string]string)
	headers["From"] = cfg.FromAddress
	headers["To"] = n.Email
	headers["Subject"] = n.Subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	var message strings.Builder
	for k, v := range headers {
		message.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	message.WriteString("\r\n")
	message.WriteString(n.Body)

	// Connect to SMTP server
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	// Use TLS if port is 465
	if cfg.SMTPPort == 465 {
		tlsConfig := &tls.Config{
			ServerName: cfg.SMTPHost,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, cfg.SMTPHost)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer client.Close()

		return s.sendWithClient(client, cfg, n.Email, message.String())
	}

	// STARTTLS for other ports
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer client.Close()

	// Try STARTTLS
	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsConfig := &tls.Config{ServerName: cfg.SMTPHost}
		if err := client.StartTLS(tlsConfig); err != nil {
			log.Warn().Err(err).Msg("STARTTLS failed, continuing without encryption")
		}
	}

	return s.sendWithClient(client, cfg, n.Email, message.String())
}

// sendWithClient sends email using an SMTP client
func (s *Scheduler) sendWithClient(client *smtp.Client, cfg config.EmailConfig, to, message string) error {
	// Authenticate if credentials provided
	if cfg.SMTPUser != "" && cfg.SMTPPassword != "" {
		auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	// Set sender
	if err := client.Mail(cfg.FromAddress); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	// Set recipient
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	// Send data
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}

	if _, err := w.Write([]byte(message)); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}
