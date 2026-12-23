package memory_test

import (
	"context"
	"testing"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"

	"github.com/stretchr/testify/require"
)

func TestConcurrentStatusUpdates(t *testing.T) {
	ctx := context.Background()
	s := service.NewOrderService(memory.NewOrderRepository())

	ord, err := s.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{
			{Name: "A", Quantity: 1, Price: 1},
		},
	})
	require.NoError(t, err)

	ord.Items[0].Name = "changed"
	ord.History[0].Status = order.StatusCompleted

	results := make(chan error, 2)

	for range 2 {
		go func() {
			_, err := s.UpdateStatus(ctx, ord.ID, order.StatusProcessing)
			results <- err
		}()
	}

	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}

	require.NoError(t, first)
	require.ErrorIs(t, second, order.ErrInvalidStatusTransition)

	saved, err := s.GetByID(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, "A", saved.Items[0].Name)
	require.Len(t, saved.History, 2)
	require.Equal(t, order.StatusNew, saved.History[0].Status)
	require.Equal(t, order.StatusProcessing, saved.History[1].Status)
}
