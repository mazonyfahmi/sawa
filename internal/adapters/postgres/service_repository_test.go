package postgres_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sawaa/backend/internal/adapters/postgres"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/service"
)

func TestServiceRepository_Create(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewServiceRepository(testDB)

	testService := &service.Service{
		ID:            uuid.MustParse("00000000-0000-0000-0001-000000000001"),
		Title:         "Test Visa Service",
		Country:       "Test Country",
		VisaType:      "tourist",
		PricePiastres: 150000,
		Description:   "Test description",
		Requirements:  []string{"Passport", "Photo"},
		Active:        true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)

	// Test create
	err := repo.Create(ctx, testService)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, testService.ID)
	require.NoError(t, err)
	assert.Equal(t, testService.Title, found.Title)
	assert.Equal(t, testService.Country, found.Country)
	assert.Equal(t, testService.PricePiastres, found.PricePiastres)
	assert.Equal(t, 2, len(found.Requirements))

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
}

func TestServiceRepository_List(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewServiceRepository(testDB)

	// Create test services
	services := []*service.Service{
		{
			ID:            uuid.MustParse("00000000-0000-0000-0001-000000000002"),
			Title:         "Service A",
			Country:       "Country A",
			VisaType:      "tourist",
			PricePiastres: 100000,
			Active:        true,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
		{
			ID:            uuid.MustParse("00000000-0000-0000-0001-000000000003"),
			Title:         "Service B",
			Country:       "Country B",
			VisaType:      "business",
			PricePiastres: 200000,
			Active:        true,
			CreatedAt:     time.Now().Add(time.Second),
			UpdatedAt:     time.Now(),
		},
		{
			ID:            uuid.MustParse("00000000-0000-0000-0001-000000000004"),
			Title:         "Service C",
			Country:       "Country A",
			VisaType:      "tourist",
			PricePiastres: 150000,
			Active:        false, // Inactive
			CreatedAt:     time.Now().Add(2 * time.Second),
			UpdatedAt:     time.Now(),
		},
	}

	// Cleanup and create
	for _, s := range services {
		_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", s.ID)
		err := repo.Create(ctx, s)
		require.NoError(t, err)
	}

	// Test list all
	result, err := repo.List(ctx, service.ServiceFilter{}, common.Pagination{Limit: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(result.Items), 3)

	// Test filter by country
	country := "Country A"
	result, err = repo.List(ctx, service.ServiceFilter{Country: &country}, common.Pagination{Limit: 10})
	require.NoError(t, err)
	for _, s := range result.Items {
		assert.Equal(t, "Country A", s.Country)
	}

	// Test filter by active
	active := true
	result, err = repo.List(ctx, service.ServiceFilter{Active: &active}, common.Pagination{Limit: 10})
	require.NoError(t, err)
	for _, s := range result.Items {
		assert.True(t, s.Active)
	}

	// Cleanup
	for _, s := range services {
		_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", s.ID)
	}
}

func TestServiceRepository_Update(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewServiceRepository(testDB)

	testService := &service.Service{
		ID:            uuid.MustParse("00000000-0000-0000-0001-000000000005"),
		Title:         "Original Title",
		Country:       "Original Country",
		VisaType:      "tourist",
		PricePiastres: 100000,
		Active:        true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
	err := repo.Create(ctx, testService)
	require.NoError(t, err)

	// Update
	testService.Title = "Updated Title"
	testService.PricePiastres = 200000
	testService.Active = false
	testService.UpdatedAt = time.Now()

	err = repo.Update(ctx, testService)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, testService.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", found.Title)
	assert.Equal(t, int64(200000), found.PricePiastres)
	assert.False(t, found.Active)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
}

func TestServiceRepository_Delete(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewServiceRepository(testDB)

	testService := &service.Service{
		ID:            uuid.MustParse("00000000-0000-0000-0001-000000000006"),
		Title:         "To Delete",
		Country:       "Country",
		VisaType:      "tourist",
		PricePiastres: 100000,
		Active:        true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
	err := repo.Create(ctx, testService)
	require.NoError(t, err)

	// Delete (soft delete)
	err = repo.Delete(ctx, testService.ID)
	require.NoError(t, err)

	// Verify - GetByID should return not found for soft-deleted
	_, err = repo.GetByID(ctx, testService.ID)
	assert.Error(t, err)

	// Hard cleanup
	_, _ = testDB.Exec("DELETE FROM services WHERE id = $1", testService.ID)
}
