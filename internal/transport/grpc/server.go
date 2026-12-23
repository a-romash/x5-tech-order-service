package grpc

import (
	"context"
	"errors"
	"fmt"

	pb "example.com/order-service/api/proto/gen/order/v1"
	"example.com/order-service/internal/model"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var errInvalidID = errors.New("invalid order id")

type OrderService interface {
	Create(ctx context.Context, items []model.Item) (model.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Order, error)
	List(ctx context.Context) ([]model.Order, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.Status) (model.Order, error)
	History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error)
}

type server struct {
	pb.UnimplementedOrderServiceServer

	service OrderService
}

func New(svc OrderService) *grpc.Server {
	srv := grpc.NewServer(grpc.UnaryInterceptor(intercept))
	pb.RegisterOrderServiceServer(srv, &server{service: svc})

	return srv
}

func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errInvalidID
	}

	return id, nil
}

func toOrder(ord model.Order) *pb.Order {
	items := make([]*pb.Item, len(ord.Items))
	for i, item := range ord.Items {
		items[i] = &pb.Item{Name: item.Name, Quantity: item.Quantity, Price: item.Price}
	}

	return &pb.Order{
		Id:         ord.ID.String(),
		Items:      items,
		TotalPrice: ord.TotalPrice,
		Status:     string(ord.Status),
		CreatedAt:  timestamppb.New(ord.CreatedAt),
	}
}

func (s *server) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	items := make([]model.Item, len(req.GetItems()))
	for i, item := range req.GetItems() {
		items[i] = model.Item{Name: item.GetName(), Quantity: item.GetQuantity(), Price: item.GetPrice()}
	}

	ord, err := s.service.Create(ctx, items)
	if err != nil {
		return nil, fmt.Errorf("CreateOrder: %w", err)
	}

	return toOrder(ord), nil
}

func (s *server) GetOrder(ctx context.Context, req *pb.OrderRequest) (*pb.Order, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	ord, err := s.service.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("GetOrder: %w", err)
	}

	return toOrder(ord), nil
}

func (s *server) ListOrders(ctx context.Context, _ *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	orders, err := s.service.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("ListOrders: %w", err)
	}

	result := make([]*pb.Order, len(orders))
	for i, ord := range orders {
		result[i] = toOrder(ord)
	}

	return &pb.ListOrdersResponse{Orders: result}, nil
}

func (s *server) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.Order, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	ord, err := s.service.UpdateStatus(ctx, id, model.Status(req.GetStatus()))
	if err != nil {
		return nil, fmt.Errorf("UpdateStatus: %w", err)
	}

	return toOrder(ord), nil
}

func (s *server) GetHistory(ctx context.Context, req *pb.OrderRequest) (*pb.HistoryResponse, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	history, err := s.service.History(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("GetHistory: %w", err)
	}

	result := make([]*pb.StatusChange, len(history))
	for i, change := range history {
		result[i] = &pb.StatusChange{Status: string(change.Status), ChangedAt: timestamppb.New(change.ChangedAt)}
	}

	return &pb.HistoryResponse{History: result}, nil
}
