use actix_web::{web, HttpResponse};
use sqlx::PgPool;

use crate::models::{CreateProductRequest, Product, UpdateStockRequest};

pub async fn health() -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({
        "status": "healthy",
        "service": "inventory-service"
    }))
}

pub async fn create_product(
    pool: web::Data<PgPool>,
    body: web::Json<CreateProductRequest>,
) -> HttpResponse {
    let description = body.description.clone().unwrap_or_default();
    let result = sqlx::query_as::<_, Product>(
        "INSERT INTO products (name, description, price, stock) VALUES ($1, $2, $3, $4) RETURNING *"
    )
    .bind(&body.name)
    .bind(&description)
    .bind(body.price)
    .bind(body.stock)
    .fetch_one(pool.get_ref())
    .await;

    match result {
        Ok(product) => HttpResponse::Created().json(product),
        Err(e) => {
            log::error!("Failed to create product: {}", e);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "Failed to create product"
            }))
        }
    }
}

pub async fn list_products(pool: web::Data<PgPool>) -> HttpResponse {
    let result = sqlx::query_as::<_, Product>("SELECT * FROM products ORDER BY id")
        .fetch_all(pool.get_ref())
        .await;

    match result {
        Ok(products) => HttpResponse::Ok().json(products),
        Err(e) => {
            log::error!("Failed to list products: {}", e);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "Failed to list products"
            }))
        }
    }
}

pub async fn get_product(pool: web::Data<PgPool>, path: web::Path<i32>) -> HttpResponse {
    let product_id = path.into_inner();
    let result = sqlx::query_as::<_, Product>("SELECT * FROM products WHERE id = $1")
        .bind(product_id)
        .fetch_optional(pool.get_ref())
        .await;

    match result {
        Ok(Some(product)) => HttpResponse::Ok().json(product),
        Ok(None) => HttpResponse::NotFound().json(serde_json::json!({
            "error": format!("Product {} not found", product_id)
        })),
        Err(e) => {
            log::error!("Failed to get product: {}", e);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "Failed to get product"
            }))
        }
    }
}

pub async fn update_stock(
    pool: web::Data<PgPool>,
    path: web::Path<i32>,
    body: web::Json<UpdateStockRequest>,
) -> HttpResponse {
    let product_id = path.into_inner();

    let result = sqlx::query_as::<_, Product>(
        "UPDATE products SET stock = stock + $1, updated_at = NOW() WHERE id = $2 AND stock + $1 >= 0 RETURNING *"
    )
    .bind(body.quantity_change)
    .bind(product_id)
    .fetch_optional(pool.get_ref())
    .await;

    match result {
        Ok(Some(product)) => HttpResponse::Ok().json(product),
        Ok(None) => HttpResponse::BadRequest().json(serde_json::json!({
            "error": "Product not found or insufficient stock"
        })),
        Err(e) => {
            log::error!("Failed to update stock: {}", e);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "error": "Failed to update stock"
            }))
        }
    }
}
