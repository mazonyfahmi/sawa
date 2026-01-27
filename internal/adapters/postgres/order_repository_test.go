package postgres_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sawaa/backend/internal/adapters/postgres"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
	"github.com/sawaa/backend/internal/domain/service"
	"github.com/sawaa/backend/internal/domain/user"
)

func setupOrderTestData(t *testing.T) (*user.User, *service.Service) {
	ctx, cancel := testContext()
	defer cancel()

	userRepo := postgres.NewUserRepository(testDB)
	serviceRepo := postgres.NewServiceRepository(testDB)

	testUser := &user.User{
		ID:            uuid.MustParse("00000000-0000-0000-0002-000000000001"),
		Email:         "ordertest@example.com",
		PasswordHash:  "test_credential_hash", // deepcode ignore HardcodedPassword: Test data
		Name:          "Order Test User",
		Phone:         "+249123456789",
		Role:          user.RoleUser,
		EmailVerified: true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	testService := &service.Service{
		ID:            uuid.MustParse("00000000-0000-0000-0002-000000000002"),
		Title:         "Order Test Service",
		Country:       "Test Country",
		VisaType:      "tourist",
		PricePiastres: 100000,
		Active:        true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM orders WHERE user_id = $1", testUser.ID)
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)

	// Create dependencies
	err := userRepo.Create(ctx, testUser)
	require.NoError(t, err)

	err = serviceRepo.Create(ctx, testService)
	require.NoError(t, err)

	return testUser, testService
}

func cleanupOrderTestData(testUser *user.User, testService *service.Service) {
	_, _ = testDB.Exec("DELETE FROM orders WHERE user_id = $1", testUser.ID)
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
}

func TestOrderRepository_Create(t *testing.T) {
	skipIfNoDatabase(t)
	testUser, testService := setupOrderTestData(t)
	defer cleanupOrderTestData(testUser, testService)

	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewOrderRepository(testDB)

	deadline := time.Now().Add(48 * time.Hour)
	testOrder := &order.Order{
		ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000003"),
		UserID:              testUser.ID,
		ServiceID:           testService.ID,
		Status:              order.StatusDraft,
		TotalAmountPiastres: 200000,
		PaymentDeadline:     &deadline,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", testOrder.ID)

	// Test create
	err := repo.Create(ctx, testOrder)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, testOrder.ID)
	require.NoError(t, err)
	assert.Equal(t, testOrder.UserID, found.UserID)
	assert.Equal(t, testOrder.ServiceID, found.ServiceID)
	assert.Equal(t, testOrder.Status, found.Status)
	assert.Equal(t, testOrder.TotalAmountPiastres, found.TotalAmountPiastres)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", testOrder.ID)
}

func TestOrderRepository_Update(t *testing.T) {
	skipIfNoDatabase(t)
	testUser, testService := setupOrderTestData(t)
	defer cleanupOrderTestData(testUser, testService)

	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewOrderRepository(testDB)

	testOrder := &order.Order{
		ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000004"),
		UserID:              testUser.ID,
		ServiceID:           testService.ID,
		Status:              order.StatusDraft,
		TotalAmountPiastres: 100000,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", testOrder.ID)
	err := repo.Create(ctx, testOrder)
	require.NoError(t, err)

	// Update status
	testOrder.Status = order.StatusPaymentRequired
	testOrder.WalletAmountPiastres = 50000
	testOrder.UpdatedAt = time.Now()

	err = repo.Update(ctx, testOrder)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, testOrder.ID)
	require.NoError(t, err)
	assert.Equal(t, order.StatusPaymentRequired, found.Status)
	assert.Equal(t, int64(50000), found.WalletAmountPiastres)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", testOrder.ID)
}

func TestOrderRepository_List(t *testing.T) {
	skipIfNoDatabase(t)
	testUser, testService := setupOrderTestData(t)
	defer cleanupOrderTestData(testUser, testService)

	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewOrderRepository(testDB)

	// Create multiple orders
	orders := []*order.Order{
		{
			ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000005"),
			UserID:              testUser.ID,
			ServiceID:           testService.ID,
			Status:              order.StatusDraft,
			TotalAmountPiastres: 100000,
			CreatedAt:           time.Now(),
			UpdatedAt:           time.Now(),
		},
		{
			ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000006"),
			UserID:              testUser.ID,
			ServiceID:           testService.ID,
			Status:              order.StatusInProcess,
			TotalAmountPiastres: 200000,
			CreatedAt:           time.Now().Add(time.Second),
			UpdatedAt:           time.Now(),
		},
	}

	for _, o := range orders {
		_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", o.ID)
		err := repo.Create(ctx, o)
		require.NoError(t, err)
	}

	// Test list by user
	result, err := repo.List(ctx, order.OrderFilter{UserID: &testUser.ID}, common.Pagination{Limit: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(result.Items), 2)

	// Test list by status
	status := order.StatusInProcess
	result, err = repo.List(ctx, order.OrderFilter{UserID: &testUser.ID, Status: &status}, common.Pagination{Limit: 10})
	require.NoError(t, err)
	for _, o := range result.Items {
		assert.Equal(t, order.StatusInProcess, o.Status)
	}

	// Cleanup
	for _, o := range orders {
		_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", o.ID)
	}
}

func TestOrderRepository_GetExpiredOrders(t *testing.T) {
	skipIfNoDatabase(t)
	testUser, testService := setupOrderTestData(t)
	defer cleanupOrderTestData(testUser, testService)

	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewOrderRepository(testDB)

	pastDeadline := time.Now().Add(-1 * time.Hour)
	futureDeadline := time.Now().Add(48 * time.Hour)

	orders := []*order.Order{
		{
			ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000007"),
			UserID:              testUser.ID,
			ServiceID:           testService.ID,
			Status:              order.StatusPaymentRequired,
			TotalAmountPiastres: 100000,
			PaymentDeadline:     &pastDeadline, // Expired
			CreatedAt:           time.Now(),
			UpdatedAt:           time.Now(),
		},
		{
			ID:                  uuid.MustParse("00000000-0000-0000-0002-000000000008"),
			UserID:              testUser.ID,
			ServiceID:           testService.ID,
			Status:              order.StatusPaymentRequired,
			TotalAmountPiastres: 100000,
			PaymentDeadline:     &futureDeadline, // Not expired
			CreatedAt:           time.Now(),
			UpdatedAt:           time.Now(),
		},
	}

	for _, o := range orders {
		_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", o.ID)
		err := repo.Create(ctx, o)
		require.NoError(t, err)
	}

	// Get expired orders
	expired, err := repo.GetExpiredOrders(ctx)
	require.NoError(t, err)

	// Should find the expired order
	found := false
	for _, o := range expired {
		if o.ID == orders[0].ID {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected expired order to be found")

	// Cleanup
	for _, o := range orders {
		_, _ = testDB.Exec("DELETE FROM orders WHERE id = $1", o.ID)
	}
}
