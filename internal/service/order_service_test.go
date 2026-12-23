package service_test

import (
	"context"
	"math"
	"testing"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/service"

	"github.com/stretchr/testify/require"
)

// A single saved order is enough to exercise the service without the memory repository.
type fakeRepo struct {
	saved order.Order
}

func (f *fakeRepo) Create(_ context.Context, ord order.Order) (order.Order, error) {
	ord.ID = 42
	f.saved = ord

	return ord, nil
}

func (f *fakeRepo) GetByID(_ context.Context, id int64) (order.Order, error) {
	if f.saved.ID == 0 || f.saved.ID != id {
		return order.Order{}, order.ErrOrderNotFound
	}

	return f.saved, nil
}

func (f *fakeRepo) List(_ context.Context) ([]order.Order, error) {
	if f.saved.ID == 0 {
		return []order.Order{}, nil
	}

	return []order.Order{f.saved}, nil
}

func (f *fakeRepo) Update(ctx context.Context, id int64, change func(*order.Order) error) (order.Order, error) {
	ord, err := f.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	if err = change(&ord); err != nil {
		return order.Order{}, err
	}

	f.saved = ord

	return ord, nil
}

func TestCreateAndRead(t *testing.T) {
	ctx := context.Background()
	s := service.NewOrderService(&fakeRepo{})

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Empty(t, list)

	items := []order.Item{
		{Name: "Keyboard", Quantity: 2, Price: 500},
		{Name: "Mouse", Quantity: 3, Price: 120},
	}

	ord, err := s.Create(ctx, order.CreateOrderInput{Items: items})
	require.NoError(t, err)
	require.Equal(t, int64(42), ord.ID)
	require.Equal(t, items, ord.Items)
	require.Equal(t, int64(1360), ord.TotalPrice)
	require.Equal(t, order.StatusNew, ord.Status)
	require.False(t, ord.CreatedAt.IsZero())
	require.Equal(t, []order.StatusChange{{Status: order.StatusNew, ChangedAt: ord.CreatedAt}}, ord.History)

	got, err := s.GetByID(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, ord, got)

	list, err = s.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []order.Order{ord}, list)

	_, err = s.GetByID(ctx, 7)
	require.ErrorIs(t, err, order.ErrOrderNotFound)

	_, err = s.History(ctx, 7)
	require.ErrorIs(t, err, order.ErrOrderNotFound)

	_, err = s.UpdateStatus(ctx, 7, order.StatusProcessing)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
}

func TestInvalidOrder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		items []order.Item
	}{
		{"missing", nil},
		{"empty", []order.Item{}},
		{"empty name", []order.Item{{Quantity: 1, Price: 1}}},
		{"blank name", []order.Item{{Name: " ", Quantity: 1, Price: 1}}},
		{"zero quantity", []order.Item{{Name: "A", Price: 1}}},
		{"negative quantity", []order.Item{{Name: "A", Quantity: -1, Price: 1}}},
		{"zero price", []order.Item{{Name: "A", Quantity: 1}}},
		{"negative price", []order.Item{{Name: "A", Quantity: 1, Price: -1}}},
		{"product overflow", []order.Item{{Name: "A", Quantity: 2, Price: math.MaxInt64}}},
		{"sum overflow", []order.Item{
			{Name: "A", Quantity: 1, Price: math.MaxInt64},
			{Name: "B", Quantity: 1, Price: 1},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			s := service.NewOrderService(repo)

			_, err := s.Create(context.Background(), order.CreateOrderInput{Items: tc.items})
			require.ErrorIs(t, err, order.ErrInvalidOrder)
			require.Zero(t, repo.saved)
		})
	}
}

func TestTransitions(t *testing.T) {
	statuses := []order.Status{
		order.StatusNew,
		order.StatusProcessing,
		order.StatusCompleted,
		order.StatusCancelled,
	}

	allowed := map[[2]order.Status]bool{
		{"new", "processing"}:       true,
		{"new", "cancelled"}:        true,
		{"processing", "completed"}: true,
		{"processing", "cancelled"}: true,
	}

	for _, from := range statuses {
		for _, to := range append(statuses, "unknown") {
			t.Run(string(from)+" to "+string(to), func(t *testing.T) {
				initial := order.Order{
					ID:      1,
					Status:  from,
					History: []order.StatusChange{{Status: from}},
				}
				repo := &fakeRepo{saved: initial}
				s := service.NewOrderService(repo)

				got, err := s.UpdateStatus(context.Background(), 1, to)
				if allowed[[2]order.Status{from, to}] {
					require.NoError(t, err)
					require.Equal(t, to, got.Status)
					require.Equal(t, got, repo.saved)
					require.Len(t, got.History, 2)
					require.Equal(t, to, got.History[1].Status)

					return
				}

				if to == "unknown" {
					require.ErrorIs(t, err, order.ErrInvalidStatus)
				} else {
					require.ErrorIs(t, err, order.ErrInvalidStatusTransition)
				}

				require.Equal(t, initial, repo.saved)
			})
		}
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	s := service.NewOrderService(&fakeRepo{})

	ord, err := s.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{
			{Name: "A", Quantity: 1, Price: 1},
		},
	})
	require.NoError(t, err)

	want := []order.Status{order.StatusNew, order.StatusProcessing, order.StatusCompleted}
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

type failingRepo struct {
	order.Repository
}

func (failingRepo) Create(context.Context, order.Order) (order.Order, error) {
	return order.Order{}, context.DeadlineExceeded
}

func (failingRepo) List(context.Context) ([]order.Order, error) {
	return nil, context.DeadlineExceeded
}

func TestRepositoryErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cause := context.DeadlineExceeded
	s := service.NewOrderService(failingRepo{Repository: nil})

	_, err := s.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500}},
	})
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "create order")

	_, err = s.List(ctx)
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "list orders")
}
