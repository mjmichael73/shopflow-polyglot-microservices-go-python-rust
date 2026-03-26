mod config;
mod db;
mod grpc_service;
mod handlers;
mod models;
mod proto;

use actix_web::{web, App, HttpServer};
use tonic::transport::Server as TonicServer;

use crate::config::Config;
use crate::grpc_service::InventoryServiceImpl;
use crate::proto::inventory::inventory_service_server::InventoryServiceServer;

#[tokio::main]
async fn main() -> std::io::Result<()> {
    dotenvy::dotenv().ok();
    env_logger::init();

    let config = Config::from_env();
    let pool = db::create_pool(&config.database_url).await;
    db::run_migrations(&pool).await;

    let grpc_pool = pool.clone();
    let grpc_port = config.grpc_port;
    tokio::spawn(async move {
        let addr = format!("0.0.0.0:{}", grpc_port).parse().unwrap();
        let inventory_service = InventoryServiceImpl { pool: grpc_pool };
        log::info!("gRPC server listening on {}", addr);
        TonicServer::builder()
            .add_service(InventoryServiceServer::new(inventory_service))
            .serve(addr)
            .await
            .expect("gRPC server failed");
    });

    let rest_pool = pool.clone();
    let rest_port = config.rest_port;
    log::info!("REST server listening on 0.0.0.0:{}", rest_port);

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(rest_pool.clone()))
            .route("/health", web::get().to(handlers::health))
            .route("/api/v1/products", web::post().to(handlers::create_product))
            .route("/api/v1/products", web::get().to(handlers::list_products))
            .route("/api/v1/products/{id}", web::get().to(handlers::get_product))
            .route(
                "/api/v1/products/{id}/stock",
                web::put().to(handlers::update_stock),
            )
    })
    .bind(format!("0.0.0.0:{}", rest_port))?
    .run()
    .await
}

#[cfg(test)]
mod tests {
    use actix_web::{test, web, App};
    use crate::handlers;

    #[actix_web::test]
    async fn test_health_endpoint() {
        let app = test::init_service(
            App::new().route("/health", web::get().to(handlers::health)),
        )
        .await;

        let req = test::TestRequest::get().uri("/health").to_request();
        let resp = test::call_service(&app, req).await;
        assert!(resp.status().is_success());

        let body: serde_json::Value = test::read_body_json(resp).await;
        assert_eq!(body["status"], "healthy");
        assert_eq!(body["service"], "inventory-service");
    }

    #[actix_web::test]
    async fn test_create_product_request_deserialization() {
        let json = r#"{"name": "Widget", "description": "A fine widget", "price": 9.99, "stock": 100}"#;
        let req: crate::models::CreateProductRequest = serde_json::from_str(json).unwrap();
        assert_eq!(req.name, "Widget");
        assert_eq!(req.price, 9.99);
        assert_eq!(req.stock, 100);
        assert_eq!(req.description.unwrap(), "A fine widget");
    }

    #[actix_web::test]
    async fn test_create_product_request_without_description() {
        let json = r#"{"name": "Gadget", "price": 19.99, "stock": 50}"#;
        let req: crate::models::CreateProductRequest = serde_json::from_str(json).unwrap();
        assert_eq!(req.name, "Gadget");
        assert!(req.description.is_none());
    }

    #[actix_web::test]
    async fn test_product_serialization() {
        let product = crate::models::Product {
            id: 1,
            name: "Test Product".to_string(),
            description: "A test product".to_string(),
            price: 29.99,
            stock: 42,
            created_at: None,
            updated_at: None,
        };
        let json = serde_json::to_string(&product).unwrap();
        assert!(json.contains("Test Product"));
        assert!(json.contains("29.99"));
        assert!(json.contains("42"));
    }

    #[actix_web::test]
    async fn test_config_defaults() {
        std::env::remove_var("DATABASE_URL");
        std::env::remove_var("REST_PORT");
        std::env::remove_var("GRPC_PORT");
        let config = crate::config::Config::from_env();
        assert_eq!(config.rest_port, 8003);
        assert_eq!(config.grpc_port, 50052);
    }
}
