package postgres_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sawaa/backend/internal/adapters/postgres"
	"github.com/sawaa/backend/internal/domain/user"
)

func TestUserRepository_Create(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewUserRepository(testDB)

	testUser := &user.User{
		ID:            uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Email:         "test@example.com",
		PasswordHash:  TestPasswordHash,
		Name:          "Test User",
		Phone:         "+249123456789",
		Role:          user.RoleUser,
		EmailVerified: false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup first
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)

	// Test create
	err := repo.Create(ctx, testUser)
	require.NoError(t, err)

	// Verify user exists
	found, err := repo.GetByID(ctx, testUser.ID)
	require.NoError(t, err)
	assert.Equal(t, testUser.Email, found.Email)
	assert.Equal(t, testUser.Name, found.Name)
	assert.Equal(t, testUser.Role, found.Role)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewUserRepository(testDB)

	testUser := &user.User{
		ID:            uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		Email:         "findbyemail@example.com",
		PasswordHash:  TestPasswordHash,
		Name:          "Find By Email User",
		Phone:         "+249999999999",
		Role:          user.RoleUser,
		EmailVerified: true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
	err := repo.Create(ctx, testUser)
	require.NoError(t, err)

	// Test GetByEmail
	found, err := repo.GetByEmail(ctx, testUser.Email)
	require.NoError(t, err)
	assert.Equal(t, testUser.ID, found.ID)
	assert.Equal(t, testUser.Email, found.Email)

	// Test not found
	_, err = repo.GetByEmail(ctx, "nonexistent@example.com")
	assert.Error(t, err)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
}

func TestUserRepository_Update(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewUserRepository(testDB)

	testUser := &user.User{
		ID:            uuid.MustParse("00000000-0000-0000-0000-000000000003"),
		Email:         "update@example.com",
		PasswordHash:  TestPasswordHash,
		Name:          "Original Name",
		Phone:         "+249111111111",
		Role:          user.RoleUser,
		EmailVerified: false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
	err := repo.Create(ctx, testUser)
	require.NoError(t, err)

	// Update user
	testUser.Name = "Updated Name"
	testUser.EmailVerified = true
	testUser.UpdatedAt = time.Now()

	err = repo.Update(ctx, testUser)
	require.NoError(t, err)

	// Verify update
	found, err := repo.GetByID(ctx, testUser.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", found.Name)
	assert.True(t, found.EmailVerified)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
}

func TestUserRepository_EmailExists(t *testing.T) {
	skipIfNoDatabase(t)
	ctx, cancel := testContext()
	defer cancel()

	repo := postgres.NewUserRepository(testDB)

	testUser := &user.User{
		ID:            uuid.MustParse("00000000-0000-0000-0000-000000000004"),
		Email:         "exists@example.com",
		PasswordHash:  TestPasswordHash,
		Name:          "Exists User",
		Phone:         "+249222222222",
		Role:          user.RoleUser,
		EmailVerified: true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Cleanup and create
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
	err := repo.Create(ctx, testUser)
	require.NoError(t, err)

	// Test exists
	exists, err := repo.EmailExists(ctx, testUser.Email)
	require.NoError(t, err)
	assert.True(t, exists)

	// Test not exists
	exists, err = repo.EmailExists(ctx, "notexists@example.com")
	require.NoError(t, err)
	assert.False(t, exists)

	// Cleanup
	_, _ = testDB.Exec("DELETE FROM users WHERE id = $1", testUser.ID)
}
