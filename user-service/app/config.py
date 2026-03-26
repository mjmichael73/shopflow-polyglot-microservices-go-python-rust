from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    database_url: str = "postgresql+asyncpg://shopflow:shopflow_secret@localhost:5433/userdb"
    jwt_secret: str = "your-super-secret-jwt-key-change-in-production"
    jwt_algorithm: str = "HS256"
    jwt_expiration_minutes: int = 30
    grpc_port: int = 50051
    rest_port: int = 8001

    model_config = {"env_file": ".env"}


settings = Settings()
