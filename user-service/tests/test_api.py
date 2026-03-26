import pytest
from httpx import AsyncClient

from app.auth import create_access_token, hash_password, verify_password, decode_access_token


@pytest.mark.asyncio
async def test_health(client: AsyncClient):
    response = await client.get("/health")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "healthy"
    assert data["service"] == "user-service"


@pytest.mark.asyncio
async def test_register_user(client: AsyncClient):
    response = await client.post(
        "/api/v1/users/register",
        json={
            "username": "testuser",
            "email": "test@example.com",
            "password": "securepass123",
        },
    )
    assert response.status_code == 201
    data = response.json()
    assert data["username"] == "testuser"
    assert data["email"] == "test@example.com"
    assert "id" in data
    assert "created_at" in data


@pytest.mark.asyncio
async def test_register_duplicate_user(client: AsyncClient):
    user_data = {
        "username": "dupuser",
        "email": "dup@example.com",
        "password": "securepass123",
    }
    await client.post("/api/v1/users/register", json=user_data)
    response = await client.post("/api/v1/users/register", json=user_data)
    assert response.status_code == 409


@pytest.mark.asyncio
async def test_register_invalid_data(client: AsyncClient):
    response = await client.post(
        "/api/v1/users/register",
        json={"username": "ab", "email": "bad", "password": "123"},
    )
    assert response.status_code == 422


@pytest.mark.asyncio
async def test_login_success(client: AsyncClient):
    await client.post(
        "/api/v1/users/register",
        json={
            "username": "loginuser",
            "email": "login@example.com",
            "password": "securepass123",
        },
    )
    response = await client.post(
        "/api/v1/users/login",
        json={"email": "login@example.com", "password": "securepass123"},
    )
    assert response.status_code == 200
    data = response.json()
    assert "access_token" in data
    assert data["token_type"] == "bearer"


@pytest.mark.asyncio
async def test_login_wrong_password(client: AsyncClient):
    await client.post(
        "/api/v1/users/register",
        json={
            "username": "wrongpw",
            "email": "wrong@example.com",
            "password": "correctpass",
        },
    )
    response = await client.post(
        "/api/v1/users/login",
        json={"email": "wrong@example.com", "password": "incorrectpass"},
    )
    assert response.status_code == 401


@pytest.mark.asyncio
async def test_login_nonexistent_user(client: AsyncClient):
    response = await client.post(
        "/api/v1/users/login",
        json={"email": "noone@example.com", "password": "whatever"},
    )
    assert response.status_code == 401


@pytest.mark.asyncio
async def test_get_me(client: AsyncClient):
    await client.post(
        "/api/v1/users/register",
        json={
            "username": "meuser",
            "email": "me@example.com",
            "password": "securepass123",
        },
    )
    login_resp = await client.post(
        "/api/v1/users/login",
        json={"email": "me@example.com", "password": "securepass123"},
    )
    token = login_resp.json()["access_token"]

    response = await client.get(
        "/api/v1/users/me",
        headers={"Authorization": f"Bearer {token}"},
    )
    assert response.status_code == 200
    data = response.json()
    assert data["username"] == "meuser"
    assert data["email"] == "me@example.com"


@pytest.mark.asyncio
async def test_get_me_no_token(client: AsyncClient):
    response = await client.get("/api/v1/users/me")
    assert response.status_code == 403


@pytest.mark.asyncio
async def test_get_me_invalid_token(client: AsyncClient):
    response = await client.get(
        "/api/v1/users/me",
        headers={"Authorization": "Bearer invalid.token.here"},
    )
    assert response.status_code == 401


def test_hash_password():
    hashed = hash_password("mypassword")
    assert hashed != "mypassword"
    assert verify_password("mypassword", hashed)
    assert not verify_password("wrongpassword", hashed)


def test_create_and_decode_token():
    token = create_access_token({"user_id": 1, "email": "a@b.com", "username": "alice"})
    payload = decode_access_token(token)
    assert payload is not None
    assert payload["user_id"] == 1
    assert payload["email"] == "a@b.com"


def test_decode_invalid_token():
    assert decode_access_token("not.a.valid.token") is None
