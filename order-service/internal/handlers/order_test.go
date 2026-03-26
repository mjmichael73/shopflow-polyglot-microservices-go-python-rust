package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shopflow/order-service/internal/grpcclient"
	"github.com/shopflow/order-service/internal/models"
	inventorypb "github.com/shopflow/order-service/proto/inventorypb"
	userpb "github.com/shopflow/order-service/proto/userpb"
)

func TestHealthEndpoint(t *testing.T) {
	handler := &OrderHandler{}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handler.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "healthy" {
		t.Errorf("expected healthy status, got %s", resp["status"])
	}
	if resp["service"] != "order-service" {
		t.Errorf("expected order-service, got %s", resp["service"])
	}
}

func TestCreateOrderNoToken(t *testing.T) {
	handler := &OrderHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestCreateOrderInvalidToken(t *testing.T) {
	mock := &grpcclient.MockGRPCClients{
		ValidateTokenFn: func(token string) (*userpb.ValidateTokenResponse, error) {
			return &userpb.ValidateTokenResponse{Valid: false}, nil
		},
	}
	handler := &OrderHandler{Clients: mock}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestCreateOrderInvalidBody(t *testing.T) {
	mock := &grpcclient.MockGRPCClients{
		ValidateTokenFn: func(token string) (*userpb.ValidateTokenResponse, error) {
			return &userpb.ValidateTokenResponse{Valid: true, UserId: 1, Email: "test@example.com"}, nil
		},
	}
	handler := &OrderHandler{Clients: mock}

	body := bytes.NewBufferString(`{"product_id": 0, "quantity": -1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", body)
	req.Header.Set("Authorization", "Bearer valid-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCreateOrderInsufficientStock(t *testing.T) {
	mock := &grpcclient.MockGRPCClients{
		ValidateTokenFn: func(token string) (*userpb.ValidateTokenResponse, error) {
			return &userpb.ValidateTokenResponse{Valid: true, UserId: 1}, nil
		},
		GetProductFn: func(productID int32) (*inventorypb.GetProductResponse, error) {
			return &inventorypb.GetProductResponse{
				ProductId: 1, Name: "Widget", Price: 9.99, Stock: 5,
			}, nil
		},
		CheckStockFn: func(productID int32, quantity int32) (*inventorypb.CheckStockResponse, error) {
			return &inventorypb.CheckStockResponse{Available: false, CurrentStock: 5}, nil
		},
	}
	handler := &OrderHandler{Clients: mock}

	body := bytes.NewBufferString(`{"product_id": 1, "quantity": 100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", body)
	req.Header.Set("Authorization", "Bearer valid-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestListOrdersNoToken(t *testing.T) {
	handler := &OrderHandler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	w := httptest.NewRecorder()

	handler.ListOrders(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestGetOrderNoToken(t *testing.T) {
	handler := &OrderHandler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/1", nil)
	w := httptest.NewRecorder()

	handler.GetOrder(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestExtractToken(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		expected string
	}{
		{"valid bearer", "Bearer mytoken123", "mytoken123"},
		{"no prefix", "mytoken123", ""},
		{"empty", "", ""},
		{"only bearer", "Bearer ", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			got := extractToken(req)
			if got != tc.expected {
				t.Errorf("extractToken(%q) = %q, want %q", tc.header, got, tc.expected)
			}
		})
	}
}

func TestOrderToResponse(t *testing.T) {
	order := models.Order{
		ID:         1,
		UserID:     42,
		ProductID:  10,
		Quantity:   3,
		TotalPrice: 29.97,
		Status:     "confirmed",
	}
	resp := order.ToResponse()
	if resp.ID != 1 {
		t.Errorf("expected ID 1, got %d", resp.ID)
	}
	if resp.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", resp.UserID)
	}
	if resp.TotalPrice != 29.97 {
		t.Errorf("expected TotalPrice 29.97, got %f", resp.TotalPrice)
	}
	if resp.Status != "confirmed" {
		t.Errorf("expected status confirmed, got %s", resp.Status)
	}
}
