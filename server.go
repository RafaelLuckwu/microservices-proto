package grpc

import (
    "context"
    "fmt"
    "net"
    "log"

    pb "github.com/ruandg/microservices-proto/golang/order"
    "github.com/ruandg/microservices/order/config"
    "github.com/ruandg/microservices/order/internal/application/core/domain"
    "github.com/ruandg/microservices/order/internal/ports"
    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
)

type Adapter struct {
    api ports.APIPort
    port int
    pb.UnimplementedOrderServer
}

func NewAdapter(api ports.APIPort, port int) *Adapter {
    return &Adapter{api: api, port: port}
}

func (a Adapter) Create(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
    var items []domain.OrderItem
    for _, it := range req.OrderItems {
        items = append(items, domain.OrderItem{
            ProductCode: it.ProductCode,
            UnitPrice: it.UnitPrice,
            Quantity: it.Quantity,
        })
    }
    order := domain.NewOrder(int64(req.CostumerId), items)
    saved, err := a.api.PlaceOrder(order)
    if err != nil {
        return nil, err
    }
    return &pb.CreateOrderResponse{OrderId: int32(saved.ID)}, nil
}

func (a Adapter) Run() {
    lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
    if err != nil {
        log.Fatalf("Error listening: %v", err)
    }
    server := grpc.NewServer()
    pb.RegisterOrderServer(server, a)
    if config.GetEnv() == "development" {
        reflection.Register(server)
    }
    if err := server.Serve(lis); err != nil {
        log.Fatalf("gRPC serve error: %v", err)
    }
}
