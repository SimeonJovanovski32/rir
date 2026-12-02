"""HTTP client for the CyberMedico agent API (/api/agent/, spec 003)."""

from __future__ import annotations

import os
from dataclasses import dataclass
from typing import Any
from uuid import UUID

import httpx

API_URL_ENV = "CYBERMEDICO_API_URL"
API_KEY_ENV = "CYBERMEDICO_API_KEY"
TIMEOUT_SECONDS = 10.0


class ConfigError(Exception):
    """The environment lacks the URL or the API key."""


class BackendError(Exception):
    """CyberMedico refused the request or could not be reached."""

    def __init__(self, status: int | None, message: str) -> None:
        self.status = status
        self.message = message
        prefix = f"CyberMedico returned {status}" if status else "CyberMedico request failed"
        super().__init__(f"{prefix}: {message}")


@dataclass(frozen=True)
class Config:
    api_url: str
    api_key: str

    def __repr__(self) -> str:  # never show the key, not even in a traceback
        return f"Config(api_url={self.api_url!r}, api_key='***')"


def load_config() -> Config:
    """Reads the backend URL and the API key from the environment only."""
    api_url = os.environ.get(API_URL_ENV, "").strip()
    api_key = os.environ.get(API_KEY_ENV, "").strip()

    missing = [name for name, value in ((API_URL_ENV, api_url), (API_KEY_ENV, api_key)) if not value]
    if missing:
        raise ConfigError(f"Set {' and '.join(missing)} in the environment of the MCP server")

    return Config(api_url=api_url.rstrip("/"), api_key=api_key)


class CyberMedicoClient:
    """Calls the agent API with the key in X-API-Key. Use as an async context manager."""

    def __init__(self, config: Config, transport: httpx.AsyncBaseTransport | None = None) -> None:
        self._http = httpx.AsyncClient(
            base_url=config.api_url,
            headers={"X-API-Key": config.api_key, "Accept": "application/json"},
            timeout=TIMEOUT_SECONDS,
            transport=transport,
        )

    async def __aenter__(self) -> CyberMedicoClient:
        return self

    async def __aexit__(self, *exc: object) -> None:
        await self._http.aclose()

    async def list_doctors(self) -> list[dict[str, Any]]:
        return await self._request("GET", "/api/agent/doctors")

    async def set_availability(self, doctor_id: UUID, available: bool) -> dict[str, Any]:
        return await self._request(
            "POST",
            f"/api/agent/doctors/{doctor_id}/availability",
            json={"available": available},
        )

    async def change_provision(self, doctor_id: UUID, provision: int, reason: str) -> dict[str, Any]:
        return await self._request(
            "POST",
            f"/api/agent/doctors/{doctor_id}/provision",
            json={"provision": provision, "reason": reason},
        )

    async def _request(self, method: str, path: str, json: dict[str, Any] | None = None) -> Any:
        try:
            response = await self._http.request(method, path, json=json)
        except httpx.HTTPError as err:
            raise BackendError(None, f"could not reach {self._http.base_url} ({type(err).__name__})") from None

        if response.is_error:
            raise BackendError(response.status_code, _error_message(response))

        return response.json()


def _error_message(response: httpx.Response) -> str:
    """The "error" field of the backend's JSON error, or the reason phrase."""
    try:
        body = response.json()
    except ValueError:
        return response.reason_phrase or "unexpected response"

    if isinstance(body, dict) and isinstance(body.get("error"), str):
        return body["error"]

    return response.reason_phrase or "unexpected response"
