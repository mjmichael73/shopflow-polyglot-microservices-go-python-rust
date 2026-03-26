package config

import "os"

type Config struct {
	DatabaseURL      string
	RESTPort         string
	UserGRPCAddr     string
	InventoryGRPCAddr string
}

func Load() *Config {
	return &Config{
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://shopflow:shopflow_secret@localhost:5434/orderdb?sslmode=disable"),
		RESTPort:          getEnv("REST_PORT", "8002"),
		UserGRPCAddr:      getEnv("USER_GRPC_ADDR", "localhost:50051"),
		InventoryGRPCAddr: getEnv("INVENTORY_GRPC_ADDR", "localhost:50052"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
