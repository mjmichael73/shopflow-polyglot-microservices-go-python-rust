import os

import pytest

GATEWAY_URL = os.getenv("GATEWAY_URL", "http://localhost:8000")


@pytest.fixture(scope="session")
def base_url():
    return GATEWAY_URL
