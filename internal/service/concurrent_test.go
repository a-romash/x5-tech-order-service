package service_test

import (
	"context"
	"testing"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo/memory"
	"example.com/order-service/internal/service"

	"github.com/stretchr/testify/require"
)

func TestConcurrentStatusUpdates(t *testing.T) {
	ctx := context.Background()
	s := service.New(memory.New(), receipts(t))

	ord, err := s.Create(ctx, []model.Item{
		{Name: "A", Quantity: 1, Price: 1},
	})
	require.NoError(t, err)

	ord.Items[0].Name = "changed"

	results := make(chan error, 2)

	for range 2 {
		go func() {
			_, err := s.UpdateStatus(ctx, ord.ID, model.StatusProcessing)
			results <- err
		}()
	}

	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}

	require.NoError(t, first)
	require.ErrorIs(t, second, service.ErrInvalidStatusTransition)

	saved, err := s.GetByID(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, "A", saved.Items[0].Name)

	history, err := s.History(ctx, ord.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, model.StatusNew, history[0].Status)
	require.Equal(t, model.StatusProcessing, history[1].Status)
}
