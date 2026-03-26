package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/shopflow/order-service/internal/config"
	"github.com/shopflow/order-service/internal/database"
	"github.com/shopflow/order-service/internal/grpcclient"
	"github.com/shopflow/order-service/internal/handlers"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	db := database.Connect(cfg.DatabaseURL)
	defer db.Close()
	database.RunMigrations(db)

	clients := grpcclient.NewGRPCClients(cfg.UserGRPCAddr, cfg.InventoryGRPCAddr)
	defer clients.Close()

	handler := handlers.NewOrderHandler(db, clients)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /api/v1/orders", handler.CreateOrder)
	mux.HandleFunc("GET /api/v1/orders", handler.ListOrders)
	mux.HandleFunc("GET /api/v1/orders/{id}", handler.GetOrder)

	addr := "0.0.0.0:" + cfg.RESTPort
	log.Printf("Order service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
