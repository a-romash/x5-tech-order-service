package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	pb "example.com/order-service/api/proto/gen/order/v1"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	addr := flag.String("addr", "localhost:9090", "gRPC endpoint")
	id := flag.String("id", "", "order UUID")
	traceID := flag.String("trace-id", uuid.NewString(), "trace ID")

	flag.Parse()

	err := getOrder(*addr, *id, *traceID)
	if err != nil {
		log.Fatal(err)
	}
}

func getOrder(addr, id, traceID string) error {
	const timeout = 5 * time.Second

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("gRPC: %w", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", traceID)
	client := pb.NewOrderServiceClient(conn)

	order, err := client.GetOrder(ctx, &pb.OrderRequest{Id: id})
	if err != nil {
		return fmt.Errorf("gRPC: %w", err)
	}

	_, err = os.Stdout.WriteString(protojson.Format(order) + "\n")
	if err != nil {
		return fmt.Errorf("write order: %w", err)
	}

	return nil
}
