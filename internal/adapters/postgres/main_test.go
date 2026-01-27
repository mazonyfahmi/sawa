package postgres_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

var testDB *sql.DB

// TestMain sets up and tears down the test database
func TestMain(m *testing.M) {
	var err error
	testDB, err = setupTestDB()
	if err != nil {
		fmt.Printf("Warning: Failed to setup test DB: %v. Integration tests will be skipped.\n", err)
	}

	code := m.Run()

	if testDB != nil {
		testDB.Close()
	}

	os.Exit(code)
}

func setupTestDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "sawaa")
	password := getEnv("DB_PASSWORD", "sawaa_test")
	dbname := getEnv("DB_NAME", "sawaa_test")
	sslmode := getEnv("DB_SSL_MODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("cannot ping database: %w", err)
	}

	// Run cleanup before tests
	if err := cleanupTestData(db); err != nil {
		return nil, fmt.Errorf("failed to cleanup test data: %w", err)
	}

	return db, nil
}

func cleanupTestData(db *sql.DB) error {
	tables := []string{
		"wallet_transactions",
		"notification_outbox",
		"chat_messages",
		"chat_threads",
		"order_step_statuses",
		"tracking_template_steps",
		"tracking_flow_templates",
		"payment_receipts",
		"traveler_documents",
		"order_travelers",
		"orders",
		"service_images",
		"services",
		"audit_logs",
		"refresh_tokens",
		"users",
	}

	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id::text LIKE 'test-%%' OR id::text LIKE '00000000-%%'", table))
		if err != nil {
			// Ignore errors for tables that might not exist
			continue
		}
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Helper to skip tests if DB is not available
func skipIfNoDatabase(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}
}

// Helper to create a test context with timeout
func testContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}
