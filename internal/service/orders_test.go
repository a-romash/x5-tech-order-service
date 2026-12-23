package service_test

import (
	"context"
	"math"
	"testing"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"
	"example.com/order-service/internal/repo/memory"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/service/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateAndRead(t *testing.T) {
	ctx := context.Background()
	s := service.New(memory.New(), receipts(t))

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Empty(t, list)

	items := []model.Item{
		{Name: "Keyboard", Quantity: 2, Price: 500},
		{Name: "Mouse", Quantity: 3, Price: 120},
	}

	ord, err := s.Create(ctx, items)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, ord.ID)
	require.Equal(t, items, ord.Items)
	require.Equal(t, int64(1360), ord.TotalPrice)
	require.Equal(t, model.StatusNew, ord.Status)
	require.False(t, ord.CreatedAt.IsZero())
	history, err := s.History(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, []model.StatusChange{{Status: model.StatusNew, ChangedAt: ord.CreatedAt}}, history)

	got, err := s.GetByID(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, ord, got)

	list, err = s.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []model.Order{ord}, list)

	_, err = s.GetByID(ctx, uuid.New())
	require.ErrorIs(t, err, service.ErrOrderNotFound)

	_, err = s.History(ctx, uuid.New())
	require.ErrorIs(t, err, service.ErrOrderNotFound)

	_, err = s.UpdateStatus(ctx, uuid.New(), model.StatusProcessing)
	require.ErrorIs(t, err, service.ErrOrderNotFound)
}

func TestInvalidOrder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		items []model.Item
	}{
		{"missing", nil},
		{"empty", []model.Item{}},
		{"empty name", []model.Item{{Quantity: 1, Price: 1}}},
		{"blank name", []model.Item{{Name: " ", Quantity: 1, Price: 1}}},
		{"zero quantity", []model.Item{{Name: "A", Price: 1}}},
		{"negative quantity", []model.Item{{Name: "A", Quantity: -1, Price: 1}}},
		{"zero price", []model.Item{{Name: "A", Quantity: 1}}},
		{"negative price", []model.Item{{Name: "A", Quantity: 1, Price: -1}}},
		{"product overflow", []model.Item{{Name: "A", Quantity: 2, Price: math.MaxInt64}}},
		{"sum overflow", []model.Item{
			{Name: "A", Quantity: 1, Price: math.MaxInt64},
			{Name: "B", Quantity: 1, Price: 1},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := memory.New()
			s := service.New(db, mocks.NewMockReceipts(t))

			_, err := s.Create(context.Background(), tc.items)
			require.ErrorIs(t, err, service.ErrInvalidOrder)
			orders, err := db.List(context.Background())
			require.NoError(t, err)
			require.Empty(t, orders)
		})
	}
}

func TestTransitions(t *testing.T) {
	statuses := []model.Status{
		model.StatusNew,
		model.StatusProcessing,
		model.StatusCompleted,
		model.StatusCancelled,
	}

	allowed := map[[2]model.Status]bool{
		{"new", "processing"}:       true,
		{"new", "cancelled"}:        true,
		{"processing", "completed"}: true,
		{"processing", "cancelled"}: true,
	}

	for _, from := range append(statuses, "unknown") {
		for _, to := range append(statuses, "unknown") {
			t.Run(string(from)+" to "+string(to), func(t *testing.T) {
				ctx := context.Background()
				db := memory.New()
				initial, err := db.Create(ctx, model.Order{Status: from})
				require.NoError(t, err)

				s := service.New(db, mocks.NewMockReceipts(t))
				got, err := s.UpdateStatus(ctx, initial.ID, to)

				saved, readErr := db.GetByID(ctx, initial.ID)
				require.NoError(t, readErr)
				history, readErr := db.History(ctx, initial.ID)
				require.NoError(t, readErr)

				if allowed[[2]model.Status{from, to}] {
					require.NoError(t, err)
					require.Equal(t, to, got.Status)
					require.Equal(t, got, saved)
					require.Len(t, history, 2)
					require.Equal(t, to, history[1].Status)

					return
				}

				if to == "unknown" {
					require.ErrorIs(t, err, service.ErrInvalidStatus)
				} else {
					require.ErrorIs(t, err, service.ErrInvalidStatusTransition)
				}

				require.Equal(t, initial, saved)
				require.Len(t, history, 1)
			})
		}
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	s := service.New(memory.New(), receipts(t))

	ord, err := s.Create(ctx, []model.Item{
		{Name: "A", Quantity: 1, Price: 1},
	})
	require.NoError(t, err)

	want := []model.Status{model.StatusNew, model.StatusProcessing, model.StatusCompleted}
	for _, status := range want[1:] {
		_, err = s.UpdateStatus(ctx, ord.ID, status)
		require.NoError(t, err)
	}

	history, err := s.History(ctx, ord.ID)
	require.NoError(t, err)
	require.Len(t, history, len(want))

	prev := ord.CreatedAt

	for i, change := range history {
		require.Equal(t, want[i], change.Status)
		require.False(t, change.ChangedAt.Before(prev))
		prev = change.ChangedAt
	}
}

func receipts(t *testing.T) *mocks.MockReceipts {
	t.Helper()
	r := mocks.NewMockReceipts(t)
	r.EXPECT().Enqueue(mock.Anything, mock.Anything).Once()

	return r
}

func TestRepositoryErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cause := context.DeadlineExceeded
	db := mocks.NewMockRepository(t)
	db.EXPECT().Create(ctx, mock.Anything).Return(model.Order{}, cause).Once()
	db.EXPECT().List(ctx).Return(nil, cause).Once()

	s := service.New(db, mocks.NewMockReceipts(t))
	_, err := s.Create(ctx, []model.Item{{Name: "Keyboard", Quantity: 1, Price: 500}})
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "create order")

	_, err = s.List(ctx)
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "list orders")
}

func TestConcurrentConflict(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id := uuid.New()
	db := mocks.NewMockRepository(t)
	db.EXPECT().GetByID(ctx, id).Return(model.Order{ID: id, Status: model.StatusNew}, nil).Once()
	db.EXPECT().ChangeStatus(ctx, id, model.StatusNew, model.StatusProcessing).Return(repo.ErrConflict).Once()

	s := service.New(db, mocks.NewMockReceipts(t))
	_, err := s.UpdateStatus(ctx, id, model.StatusProcessing)
	require.ErrorIs(t, err, service.ErrInvalidStatusTransition)
}
