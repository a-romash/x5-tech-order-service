package memory_test

import (
	"context"
	"testing"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"
	"example.com/order-service/internal/repo/memory"

	"github.com/stretchr/testify/require"
)

func TestOrdersAreIndependent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := memory.New()
	input := model.Order{
		Status:     model.StatusNew,
		Items:      []model.Item{{Name: "Tea", Quantity: 1, Price: 100}},
		TotalPrice: 100,
	}

	first, err := db.Create(ctx, input)
	require.NoError(t, err)
	second, err := db.Create(ctx, input)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID)

	input.Items[0].Name = "changed"
	orders, err := db.List(ctx)
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, first.ID, orders[0].ID)
	require.Equal(t, second.ID, orders[1].ID)
	require.Equal(t, "Tea", orders[0].Items[0].Name)

	orders[0].Items[0].Name = "changed"
	saved, err := db.GetByID(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, "Tea", saved.Items[0].Name)

	require.NoError(t, db.ChangeStatus(ctx, first.ID, model.StatusNew, model.StatusProcessing))
	err = db.ChangeStatus(ctx, first.ID, model.StatusNew, model.StatusCancelled)
	require.ErrorIs(t, err, repo.ErrConflict)

	history, err := db.History(ctx, first.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	history[1].Status = model.StatusCancelled

	history, err = db.History(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, model.StatusProcessing, history[1].Status)

	history, err = db.History(ctx, second.ID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, model.StatusNew, history[0].Status)
}
