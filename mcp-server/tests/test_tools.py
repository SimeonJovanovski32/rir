"""Tool tests without a real backend: requests go to an httpx.MockTransport."""

from __future__ import annotations

import json

import httpx
import pytest
from mcp.server.mcpserver.exceptions import ToolError

import server
from client import API_KEY_ENV, API_URL_ENV, Config, CyberMedicoClient

pytestmark = pytest.mark.anyio

DOCTOR_ID = "22222222-2222-2222-2222-222222222221"
TEST_KEY = "test-key-not-a-real-one"

DOCTORS = [
    {"id": DOCTOR_ID, "name": "Dr. Emily Carter", "specialization": "Cardiology",
     "workplace": "Clinic", "available": True, "provision": 20},
    {"id": "22222222-2222-2222-2222-222222222222", "name": "Dr. James Wilson", "specialization": "Neurology",
     "workplace": "Clinic", "available": False, "provision": None},
]


class FakeBackend:
    """Records every request and answers with a prepared status and body."""

    def __init__(self, status: int = 200, body: object = None) -> None:
        self.requests: list[httpx.Request] = []
        self.status = status
        self.body = body

    def __call__(self, request: httpx.Request) -> httpx.Response:
        self.requests.append(request)
        return httpx.Response(self.status, json=self.body)


@pytest.fixture
def backend(monkeypatch: pytest.MonkeyPatch) -> FakeBackend:
    fake = FakeBackend(body=DOCTORS[0])
    config = Config(api_url="http://cybermedico.test", api_key=TEST_KEY)
    monkeypatch.setattr(server, "get_client", lambda: CyberMedicoClient(config, transport=httpx.MockTransport(fake)))
    return fake


def result_json(result) -> object:
    return json.loads(result.content[0].text)


@pytest.mark.parametrize(
    "args",
    [
        pytest.param({"provision": 101}, id="provision above 100"),
        pytest.param({"provision": -1}, id="provision below 0"),
        pytest.param({"provision": 12.5}, id="decimal provision"),
        pytest.param({"provision": "25"}, id="provision as text"),
        pytest.param({"reason": ""}, id="empty reason"),
        pytest.param({"reason": "   "}, id="only spaces as reason"),
        pytest.param({"reason": "x" * 1001}, id="too long reason"),
        pytest.param({"doctor_id": "abc"}, id="invalid doctor id"),
    ],
)
async def test_change_provision_refuses_invalid_input_before_any_request(backend: FakeBackend, args: dict) -> None:
    arguments = {"doctor_id": DOCTOR_ID, "provision": 25, "reason": "New contract terms"} | args

    with pytest.raises(ToolError):
        await server.mcp.call_tool("change_doctor_provision", arguments)

    assert backend.requests == []


async def test_change_provision_sends_one_request(backend: FakeBackend) -> None:
    result = await server.mcp.call_tool(
        "change_doctor_provision",
        {"doctor_id": DOCTOR_ID, "provision": 25, "reason": "  New contract terms  "},
    )

    assert len(backend.requests) == 1
    request = backend.requests[0]
    assert request.method == "POST"
    assert request.url.path == f"/api/agent/doctors/{DOCTOR_ID}/provision"
    assert request.headers["X-API-Key"] == TEST_KEY
    assert json.loads(request.content) == {"provision": 25, "reason": "New contract terms"}
    assert result_json(result)["id"] == DOCTOR_ID


async def test_longest_reason_and_limits_are_accepted(backend: FakeBackend) -> None:
    for provision in (0, 100):
        await server.mcp.call_tool(
            "change_doctor_provision",
            {"doctor_id": DOCTOR_ID, "provision": provision, "reason": "x" * 1000},
        )

    assert len(backend.requests) == 2


async def test_set_availability_sends_the_wanted_state(backend: FakeBackend) -> None:
    await server.mcp.call_tool("set_doctor_availability", {"doctor_id": DOCTOR_ID, "available": False})

    assert len(backend.requests) == 1
    assert backend.requests[0].url.path == f"/api/agent/doctors/{DOCTOR_ID}/availability"
    assert json.loads(backend.requests[0].content) == {"available": False}


@pytest.mark.parametrize(
    ("available", "want"),
    [
        pytest.param(None, ["Dr. Emily Carter", "Dr. James Wilson"], id="all"),
        pytest.param(True, ["Dr. Emily Carter"], id="only available"),
        pytest.param(False, ["Dr. James Wilson"], id="only unavailable"),
    ],
)
async def test_list_doctors_filters_by_availability(backend: FakeBackend, available: bool | None, want: list[str]) -> None:
    backend.body = DOCTORS
    arguments = {} if available is None else {"available": available}

    result = await server.mcp.call_tool("list_doctors", arguments)

    # A list comes back as one text item per doctor and whole in structured content.
    assert [doctor["name"] for doctor in result.structured_content["result"]] == want
    assert len(result.content) == len(want)
    assert backend.requests[0].method == "GET"
    assert backend.requests[0].url.path == "/api/agent/doctors"


@pytest.mark.parametrize(
    ("status", "error"),
    [
        pytest.param(400, "Provision must be a whole number between 0 and 100", id="validation"),
        pytest.param(401, "missing or invalid API key", id="wrong key"),
        pytest.param(404, "doctor not found", id="unknown doctor"),
    ],
)
async def test_backend_errors_reach_the_agent(backend: FakeBackend, status: int, error: str) -> None:
    backend.status, backend.body = status, {"error": error}

    with pytest.raises(ToolError, match=f"CyberMedico returned {status}: {error}"):
        await server.mcp.call_tool("set_doctor_availability", {"doctor_id": DOCTOR_ID, "available": True})


async def test_unreachable_backend_is_a_tool_error(monkeypatch: pytest.MonkeyPatch) -> None:
    def refuse(request: httpx.Request) -> httpx.Response:
        raise httpx.ConnectError("connection refused", request=request)

    config = Config(api_url="http://cybermedico.test", api_key=TEST_KEY)
    monkeypatch.setattr(server, "get_client", lambda: CyberMedicoClient(config, transport=httpx.MockTransport(refuse)))

    with pytest.raises(ToolError, match="could not reach") as raised:
        await server.mcp.call_tool("list_doctors", {})

    assert TEST_KEY not in str(raised.value)


@pytest.mark.parametrize("missing", [API_KEY_ENV, API_URL_ENV])
async def test_missing_configuration_names_the_variable(monkeypatch: pytest.MonkeyPatch, missing: str) -> None:
    monkeypatch.setenv(API_URL_ENV, "http://cybermedico.test")
    monkeypatch.setenv(API_KEY_ENV, TEST_KEY)
    monkeypatch.delenv(missing)

    with pytest.raises(ToolError, match=missing) as raised:
        await server.mcp.call_tool("list_doctors", {})

    assert TEST_KEY not in str(raised.value)


def test_config_repr_hides_the_key() -> None:
    assert TEST_KEY not in repr(Config(api_url="http://cybermedico.test", api_key=TEST_KEY))


async def test_tools_describe_themselves() -> None:
    tools = {tool.name: tool for tool in await server.mcp.list_tools()}

    assert set(tools) == {"list_doctors", "set_doctor_availability", "change_doctor_provision"}
    for tool in tools.values():
        assert tool.description

    provision = tools["change_doctor_provision"].input_schema["properties"]["provision"]
    assert (provision["minimum"], provision["maximum"]) == (0, 100)
    reason = tools["change_doctor_provision"].input_schema["properties"]["reason"]
    assert (reason["minLength"], reason["maxLength"]) == (1, 1000)
    assert tools["list_doctors"].annotations.read_only_hint is True


async def test_data_model_resource_reads_the_docs() -> None:
    contents = list(await server.mcp.read_resource("cybermedico://data-model"))

    assert contents[0].mime_type == "text/markdown"
    assert "doctor_financials" in contents[0].content
