package grpcclient

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inventorypb "github.com/shopflow/order-service/proto/inventorypb"
	userpb "github.com/shopflow/order-service/proto/userpb"
)

type GRPCClients struct {
	UserClient      userpb.UserServiceClient
	InventoryClient inventorypb.InventoryServiceClient
	userConn        *grpc.ClientConn
	inventoryConn   *grpc.ClientConn
}

func NewGRPCClients(userAddr, inventoryAddr string) *GRPCClients {
	userConn, err := grpc.NewClient(userAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to user service: %v", err)
	}

	inventoryConn, err := grpc.NewClient(inventoryAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to inventory service: %v", err)
	}

	return &GRPCClients{
		UserClient:      userpb.NewUserServiceClient(userConn),
		InventoryClient: inventorypb.NewInventoryServiceClient(inventoryConn),
		userConn:        userConn,
		inventoryConn:   inventoryConn,
	}
}

func (c *GRPCClients) Close() {
	if c.userConn != nil {
		c.userConn.Close()
	}
	if c.inventoryConn != nil {
		c.inventoryConn.Close()
	}
}

func (c *GRPCClients) ValidateToken(token string) (*userpb.ValidateTokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.UserClient.ValidateToken(ctx, &userpb.ValidateTokenRequest{Token: token})
}

func (c *GRPCClients) GetProduct(productID int32) (*inventorypb.GetProductResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.InventoryClient.GetProduct(ctx, &inventorypb.GetProductRequest{ProductId: productID})
}

func (c *GRPCClients) CheckStock(productID int32, quantity int32) (*inventorypb.CheckStockResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.InventoryClient.CheckStock(ctx, &inventorypb.CheckStockRequest{
		ProductId: productID,
		Quantity:  quantity,
	})
}

func (c *GRPCClients) UpdateStock(productID int32, quantityChange int32) (*inventorypb.UpdateStockResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.InventoryClient.UpdateStock(ctx, &inventorypb.UpdateStockRequest{
		ProductId:      productID,
		QuantityChange: quantityChange,
	})
}

type MockGRPCClients struct {
	ValidateTokenFn func(token string) (*userpb.ValidateTokenResponse, error)
	GetProductFn    func(productID int32) (*inventorypb.GetProductResponse, error)
	CheckStockFn    func(productID int32, quantity int32) (*inventorypb.CheckStockResponse, error)
	UpdateStockFn   func(productID int32, quantityChange int32) (*inventorypb.UpdateStockResponse, error)
}

func (m *MockGRPCClients) ValidateToken(token string) (*userpb.ValidateTokenResponse, error) {
	if m.ValidateTokenFn != nil {
		return m.ValidateTokenFn(token)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *MockGRPCClients) GetProduct(productID int32) (*inventorypb.GetProductResponse, error) {
	if m.GetProductFn != nil {
		return m.GetProductFn(productID)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *MockGRPCClients) CheckStock(productID int32, quantity int32) (*inventorypb.CheckStockResponse, error) {
	if m.CheckStockFn != nil {
		return m.CheckStockFn(productID, quantity)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *MockGRPCClients) UpdateStock(productID int32, quantityChange int32) (*inventorypb.UpdateStockResponse, error) {
	if m.UpdateStockFn != nil {
		return m.UpdateStockFn(productID, quantityChange)
	}
	return nil, fmt.Errorf("not implemented")
}

type ServiceClients interface {
	ValidateToken(token string) (*userpb.ValidateTokenResponse, error)
	GetProduct(productID int32) (*inventorypb.GetProductResponse, error)
	CheckStock(productID int32, quantity int32) (*inventorypb.CheckStockResponse, error)
	UpdateStock(productID int32, quantityChange int32) (*inventorypb.UpdateStockResponse, error)
}
