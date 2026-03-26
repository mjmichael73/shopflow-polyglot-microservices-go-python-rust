"""
End-to-End Integration Tests for ShopFlow.

These tests run against the full Docker Compose stack.
Start the stack first: `make docker-up`

Test flow:
  1. Register a user
  2. Login and get a token
  3. Create a product in inventory
  4. Place an order (triggers gRPC calls to User + Inventory services)
  5. Verify the order was created
  6. Verify stock was decremented
"""

import time
import uuid

import pytest
import requests


@pytest.fixture(scope="session")
def base_url():
    return "http://localhost:8000"


@pytest.fixture(scope="session")
def unique_id():
    return uuid.uuid4().hex[:8]


@pytest.fixture(scope="session")
def test_user(unique_id):
    return {
        "username": f"testuser_{unique_id}",
        "email": f"testuser_{unique_id}@shopflow.test",
        "password": "integration_test_password_123",
    }


@pytest.fixture(scope="session")
def registered_user(base_url, test_user):
    """Register a test user and return the response data."""
    resp = requests.post(
        f"{base_url}/api/v1/users/register",
        json=test_user,
        timeout=10,
    )
    assert resp.status_code == 201, f"Registration failed: {resp.text}"
    return resp.json()


@pytest.fixture(scope="session")
def auth_token(base_url, test_user, registered_user):
    """Login and return the JWT access token."""
    resp = requests.post(
        f"{base_url}/api/v1/users/login",
        json={
            "email": test_user["email"],
            "password": test_user["password"],
        },
        timeout=10,
    )
    assert resp.status_code == 200, f"Login failed: {resp.text}"
    data = resp.json()
    assert "access_token" in data
    return data["access_token"]


@pytest.fixture(scope="session")
def auth_headers(auth_token):
    """Return headers with the Bearer token."""
    return {"Authorization": f"Bearer {auth_token}"}


@pytest.fixture(scope="session")
def test_product(base_url):
    """Create a test product in the inventory service."""
    product_data = {
        "name": f"Integration Test Widget {uuid.uuid4().hex[:6]}",
        "description": "A widget created during integration testing",
        "price": 25.50,
        "stock": 100,
    }
    resp = requests.post(
        f"{base_url}/api/v1/products",
        json=product_data,
        timeout=10,
    )
    assert resp.status_code == 201, f"Product creation failed: {resp.text}"
    return resp.json()


class TestHealthChecks:
    """Verify all services are running and healthy."""

    def test_user_service_health(self, base_url):
        resp = requests.get(f"{base_url}/health/user", timeout=5)
        assert resp.status_code == 200
        data = resp.json()
        assert data["status"] == "healthy"
        assert data["service"] == "user-service"

    def test_order_service_health(self, base_url):
        resp = requests.get(f"{base_url}/health/order", timeout=5)
        assert resp.status_code == 200
        data = resp.json()
        assert data["status"] == "healthy"
        assert data["service"] == "order-service"

    def test_inventory_service_health(self, base_url):
        resp = requests.get(f"{base_url}/health/inventory", timeout=5)
        assert resp.status_code == 200
        data = resp.json()
        assert data["status"] == "healthy"
        assert data["service"] == "inventory-service"


class TestUserRegistrationAndAuth:
    """Test user registration and authentication flow."""

    def test_register_user(self, registered_user):
        assert "id" in registered_user
        assert "username" in registered_user
        assert "email" in registered_user

    def test_register_duplicate_user(self, base_url, test_user):
        resp = requests.post(
            f"{base_url}/api/v1/users/register",
            json=test_user,
            timeout=10,
        )
        assert resp.status_code == 409

    def test_login(self, auth_token):
        assert auth_token is not None
        assert len(auth_token) > 0

    def test_login_wrong_password(self, base_url, test_user):
        resp = requests.post(
            f"{base_url}/api/v1/users/login",
            json={
                "email": test_user["email"],
                "password": "wrong_password",
            },
            timeout=10,
        )
        assert resp.status_code == 401

    def test_get_current_user(self, base_url, auth_headers, test_user):
        resp = requests.get(
            f"{base_url}/api/v1/users/me",
            headers=auth_headers,
            timeout=10,
        )
        assert resp.status_code == 200
        data = resp.json()
        assert data["username"] == test_user["username"]
        assert data["email"] == test_user["email"]

    def test_get_current_user_no_token(self, base_url):
        resp = requests.get(f"{base_url}/api/v1/users/me", timeout=10)
        assert resp.status_code == 403


class TestInventoryManagement:
    """Test product and inventory operations."""

    def test_create_product(self, test_product):
        assert "id" in test_product
        assert test_product["price"] == 25.50
        assert test_product["stock"] == 100

    def test_list_products(self, base_url, test_product):
        resp = requests.get(f"{base_url}/api/v1/products", timeout=10)
        assert resp.status_code == 200
        products = resp.json()
        assert isinstance(products, list)
        assert len(products) >= 1

    def test_get_product_by_id(self, base_url, test_product):
        product_id = test_product["id"]
        resp = requests.get(
            f"{base_url}/api/v1/products/{product_id}",
            timeout=10,
        )
        assert resp.status_code == 200
        data = resp.json()
        assert data["id"] == product_id
        assert data["name"] == test_product["name"]

    def test_get_nonexistent_product(self, base_url):
        resp = requests.get(f"{base_url}/api/v1/products/99999", timeout=10)
        assert resp.status_code == 404


class TestOrderFlow:
    """Test the complete order placement flow with gRPC inter-service calls."""

    def test_place_order(self, base_url, auth_headers, test_product):
        """Place an order -- triggers gRPC calls to User + Inventory services."""
        resp = requests.post(
            f"{base_url}/api/v1/orders",
            json={
                "product_id": test_product["id"],
                "quantity": 3,
            },
            headers=auth_headers,
            timeout=15,
        )
        assert resp.status_code == 201, f"Order creation failed: {resp.text}"
        order = resp.json()
        assert order["product_id"] == test_product["id"]
        assert order["quantity"] == 3
        assert order["total_price"] == pytest.approx(25.50 * 3)
        assert order["status"] == "confirmed"

    def test_list_orders(self, base_url, auth_headers, test_product):
        """Verify the order appears in the user's order list."""
        resp = requests.get(
            f"{base_url}/api/v1/orders",
            headers=auth_headers,
            timeout=10,
        )
        assert resp.status_code == 200
        orders = resp.json()
        assert isinstance(orders, list)
        assert len(orders) >= 1
        latest = orders[0]
        assert latest["product_id"] == test_product["id"]

    def test_get_order_by_id(self, base_url, auth_headers, test_product):
        """Verify a specific order can be retrieved."""
        list_resp = requests.get(
            f"{base_url}/api/v1/orders",
            headers=auth_headers,
            timeout=10,
        )
        orders = list_resp.json()
        order_id = orders[0]["id"]

        resp = requests.get(
            f"{base_url}/api/v1/orders/{order_id}",
            headers=auth_headers,
            timeout=10,
        )
        assert resp.status_code == 200
        order = resp.json()
        assert order["id"] == order_id

    def test_stock_decremented(self, base_url, test_product):
        """Verify that placing the order decremented the stock."""
        time.sleep(1)
        resp = requests.get(
            f"{base_url}/api/v1/products/{test_product['id']}",
            timeout=10,
        )
        assert resp.status_code == 200
        product = resp.json()
        assert product["stock"] == 97, (
            f"Expected stock to be 97 (100 - 3), got {product['stock']}"
        )

    def test_order_without_token(self, base_url, test_product):
        """Verify that placing an order without a token fails."""
        resp = requests.post(
            f"{base_url}/api/v1/orders",
            json={"product_id": test_product["id"], "quantity": 1},
            timeout=10,
        )
        assert resp.status_code == 401

    def test_order_insufficient_stock(self, base_url, auth_headers, test_product):
        """Verify that ordering more than available stock fails."""
        resp = requests.post(
            f"{base_url}/api/v1/orders",
            json={
                "product_id": test_product["id"],
                "quantity": 99999,
            },
            headers=auth_headers,
            timeout=15,
        )
        assert resp.status_code == 400
