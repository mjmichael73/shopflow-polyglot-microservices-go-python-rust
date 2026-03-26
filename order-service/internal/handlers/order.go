package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/shopflow/order-service/internal/grpcclient"
	"github.com/shopflow/order-service/internal/models"
)

type OrderHandler struct {
	DB      *sql.DB
	Clients grpcclient.ServiceClients
}

func NewOrderHandler(db *sql.DB, clients grpcclient.ServiceClients) *OrderHandler {
	return &OrderHandler{DB: db, Clients: clients}
}

func (h *OrderHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "order-service",
	})
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	token := extractToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Missing authorization token"})
		return
	}

	userResp, err := h.Clients.ValidateToken(token)
	if err != nil || !userResp.Valid {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
		return
	}

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	if req.ProductID <= 0 || req.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "product_id and quantity must be positive"})
		return
	}

	product, err := h.Clients.GetProduct(int32(req.ProductID))
	if err != nil {
		log.Printf("Failed to get product: %v", err)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}

	stockResp, err := h.Clients.CheckStock(int32(req.ProductID), int32(req.Quantity))
	if err != nil || !stockResp.Available {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Insufficient stock"})
		return
	}

	totalPrice := product.Price * float64(req.Quantity)

	var order models.Order
	err = h.DB.QueryRow(
		`INSERT INTO orders (user_id, product_id, quantity, total_price, status)
		 VALUES ($1, $2, $3, $4, 'confirmed') RETURNING id, user_id, product_id, quantity, total_price, status, created_at, updated_at`,
		userResp.UserId, req.ProductID, req.Quantity, totalPrice,
	).Scan(&order.ID, &order.UserID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		log.Printf("Failed to create order: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create order"})
		return
	}

	_, err = h.Clients.UpdateStock(int32(req.ProductID), int32(-req.Quantity))
	if err != nil {
		log.Printf("Warning: Failed to decrement stock: %v", err)
	}

	writeJSON(w, http.StatusCreated, order.ToResponse())
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	token := extractToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Missing authorization token"})
		return
	}

	userResp, err := h.Clients.ValidateToken(token)
	if err != nil || !userResp.Valid {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
		return
	}

	rows, err := h.DB.Query(
		"SELECT id, user_id, product_id, quantity, total_price, status, created_at, updated_at FROM orders WHERE user_id = $1 ORDER BY id DESC",
		userResp.UserId,
	)
	if err != nil {
		log.Printf("Failed to list orders: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to list orders"})
		return
	}
	defer rows.Close()

	var orders []models.OrderResponse
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			continue
		}
		orders = append(orders, o.ToResponse())
	}

	if orders == nil {
		orders = []models.OrderResponse{}
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	token := extractToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Missing authorization token"})
		return
	}

	userResp, err := h.Clients.ValidateToken(token)
	if err != nil || !userResp.Valid {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid order ID"})
		return
	}
	orderID, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid order ID"})
		return
	}

	var o models.Order
	err = h.DB.QueryRow(
		"SELECT id, user_id, product_id, quantity, total_price, status, created_at, updated_at FROM orders WHERE id = $1 AND user_id = $2",
		orderID, userResp.UserId,
	).Scan(&o.ID, &o.UserID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Order not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to get order"})
		return
	}

	writeJSON(w, http.StatusOK, o.ToResponse())
}

func extractToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
