use std::env;

#[derive(Clone, Debug)]
pub struct Config {
    pub database_url: String,
    pub rest_port: u16,
    pub grpc_port: u16,
}

impl Config {
    pub fn from_env() -> Self {
        Self {
            database_url: env::var("DATABASE_URL")
                .unwrap_or_else(|_| "postgres://shopflow:shopflow_secret@localhost:5435/inventorydb".to_string()),
            rest_port: env::var("REST_PORT")
                .unwrap_or_else(|_| "8003".to_string())
                .parse()
                .expect("REST_PORT must be a number"),
            grpc_port: env::var("GRPC_PORT")
                .unwrap_or_else(|_| "50052".to_string())
                .parse()
                .expect("GRPC_PORT must be a number"),
        }
    }
}
