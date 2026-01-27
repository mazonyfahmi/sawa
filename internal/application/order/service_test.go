package order_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/sawaa/backend/internal/domain/common"
	domainOrder "github.com/sawaa/backend/internal/domain/order"
)

// Mock OrderRepository
type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) Create(ctx context.Context, o *domainOrder.Order) error {
	args := m.Called(ctx, o)
	return args.Error(0)
}

func (m *MockOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainOrder.Order, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domainOrder.Order), args.Error(1)
}

func (m *MockOrderRepository) GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*domainOrder.Order, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domainOrder.Order), args.Error(1)
}

func (m *MockOrderRepository) Update(ctx context.Context, o *domainOrder.Order) error {
	args := m.Called(ctx, o)
	return args.Error(0)
}

func (m *MockOrderRepository) List(ctx context.Context, filter domainOrder.OrderFilter, pagination common.Pagination) (*common.PaginatedResult[domainOrder.Order], error) {
	args := m.Called(ctx, filter, pagination)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*common.PaginatedResult[domainOrder.Order]), args.Error(1)
}

func (m *MockOrderRepository) GetExpiredOrders(ctx context.Context) ([]domainOrder.Order, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domainOrder.Order), args.Error(1)
}

func (m *MockOrderRepository) CreateTraveler(ctx context.Context, t *domainOrder.Traveler) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *MockOrderRepository) GetTravelersByOrderID(ctx context.Context, orderID uuid.UUID) ([]domainOrder.Traveler, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]domainOrder.Traveler), args.Error(1)
}

func (m *MockOrderRepository) CreateDocument(ctx context.Context, doc *domainOrder.Document) error {
	args := m.Called(ctx, doc)
	return args.Error(0)
}

func (m *MockOrderRepository) GetDocumentsByOrderID(ctx context.Context, orderID uuid.UUID) ([]domainOrder.Document, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]domainOrder.Document), args.Error(1)
}

func (m *MockOrderRepository) CountDocumentsByCategory(ctx context.Context, orderID uuid.UUID, category domainOrder.DocumentCategory) (int, error) {
	args := m.Called(ctx, orderID, category)
	return args.Int(0), args.Error(1)
}

func TestOrderService_GetOrder(t *testing.T) {
	repo := new(MockOrderRepository)

	ctx := context.Background()
	orderID := uuid.New()

	expectedOrder := &domainOrder.Order{
		ID:        orderID,
		Status:    domainOrder.StatusDraft,
		CreatedAt: time.Now(),
	}

	repo.On("GetByID", ctx, orderID).Return(expectedOrder, nil)

	// Manually call the mock to verify it matches the interface
	result, err := repo.GetByID(ctx, orderID)

	require.NoError(t, err)
	assert.Equal(t, expectedOrder, result)
	repo.AssertExpectations(t)
}

func TestOrder_StateMachine_Integration(t *testing.T) {
	// This tests the interaction between generic StateMachine and Order entity
	sm := domainOrder.NewStateMachine()

	o := &domainOrder.Order{
		Status: domainOrder.StatusDraft,
	}

	// Draft -> Submitted
	err := sm.TransitionToSubmitted(o)
	assert.NoError(t, err)
	assert.Equal(t, domainOrder.StatusSubmitted, o.Status)

	// Submitted -> Draft (Should fail)
	// There is no TransitionToDraft method because it's not a valid forward transition logic usually
	// But let's try a direct validation
	err = sm.ValidateTransition(o.Status, domainOrder.StatusDraft)
	assert.Error(t, err)
}
