package orders

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"example.com/order-service/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, items []model.Item) (model.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Order, error)
	List(ctx context.Context) ([]model.Order, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.Status) (model.Order, error)
	History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func orderID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidID
	}

	return id, nil
}

func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		return ErrInvalidJSON
	}

	return nil
}
