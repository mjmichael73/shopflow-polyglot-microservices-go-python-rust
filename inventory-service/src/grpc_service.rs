use sqlx::PgPool;
use tonic::{Request, Response, Status};

use crate::models::Product;
use crate::proto::inventory::inventory_service_server::InventoryService;
use crate::proto::inventory::{
    CheckStockRequest, CheckStockResponse, GetProductRequest, GetProductResponse,
    UpdateStockRequest, UpdateStockResponse,
};

pub struct InventoryServiceImpl {
    pub pool: PgPool,
}

#[tonic::async_trait]
impl InventoryService for InventoryServiceImpl {
    async fn get_product(
        &self,
        request: Request<GetProductRequest>,
    ) -> Result<Response<GetProductResponse>, Status> {
        let product_id = request.into_inner().product_id;

        let product = sqlx::query_as::<_, Product>("SELECT * FROM products WHERE id = $1")
            .bind(product_id)
            .fetch_optional(&self.pool)
            .await
            .map_err(|e| Status::internal(format!("Database error: {}", e)))?;

        match product {
            Some(p) => Ok(Response::new(GetProductResponse {
                product_id: p.id,
                name: p.name,
                description: p.description,
                price: p.price,
                stock: p.stock,
            })),
            None => Err(Status::not_found(format!(
                "Product {} not found",
                product_id
            ))),
        }
    }

    async fn check_stock(
        &self,
        request: Request<CheckStockRequest>,
    ) -> Result<Response<CheckStockResponse>, Status> {
        let req = request.into_inner();

        let product = sqlx::query_as::<_, Product>("SELECT * FROM products WHERE id = $1")
            .bind(req.product_id)
            .fetch_optional(&self.pool)
            .await
            .map_err(|e| Status::internal(format!("Database error: {}", e)))?;

        match product {
            Some(p) => Ok(Response::new(CheckStockResponse {
                available: p.stock >= req.quantity,
                current_stock: p.stock,
            })),
            None => Err(Status::not_found(format!(
                "Product {} not found",
                req.product_id
            ))),
        }
    }

    async fn update_stock(
        &self,
        request: Request<UpdateStockRequest>,
    ) -> Result<Response<UpdateStockResponse>, Status> {
        let req = request.into_inner();

        let result = sqlx::query_as::<_, Product>(
            "UPDATE products SET stock = stock + $1, updated_at = NOW() WHERE id = $2 AND stock + $1 >= 0 RETURNING *"
        )
        .bind(req.quantity_change)
        .bind(req.product_id)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| Status::internal(format!("Database error: {}", e)))?;

        match result {
            Some(p) => Ok(Response::new(UpdateStockResponse {
                success: true,
                new_stock: p.stock,
            })),
            None => Ok(Response::new(UpdateStockResponse {
                success: false,
                new_stock: -1,
            })),
        }
    }
}
