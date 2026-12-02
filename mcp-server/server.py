"""CyberMedico MCP server (spec 003).

Lets a coding agent read and change doctors in CyberMedico through the
backend's agent API. Runs over stdio; the backend URL and the API key come only
from CYBERMEDICO_API_URL and CYBERMEDICO_API_KEY.

Built on the official MCP Python SDK 2.x, where FastMCP is called MCPServer.
"""

from __future__ import annotations

from pathlib import Path
from typing import Annotated, Any
from uuid import UUID

from mcp.server.mcpserver import MCPServer
from mcp.server.mcpserver.exceptions import ToolError
from mcp.types import ToolAnnotations
from pydantic import Field, StringConstraints

from client import BackendError, ConfigError, CyberMedicoClient, load_config

# The same limits as the backend (doctors.go), so a bad value is refused here
# already, before any request.
MIN_PROVISION = 0
MAX_PROVISION = 100
MAX_REASON_LENGTH = 1000

DATA_MODEL_PATH = Path(__file__).resolve().parent.parent / "docs" / "03-podatkovni-model.md"

mcp = MCPServer(
    "cybermedico",
    instructions=(
        "Tools for the CyberMedico admin data about doctors. Call list_doctors first to find "
        "a doctor's id, then change availability or provision with it. Changing a provision "
        "emails the doctor."
    ),
)

DoctorId = Annotated[UUID, Field(description="The doctor's id, as list_doctors returns it")]


def get_client() -> CyberMedicoClient:
    """A client for the backend; tests replace it with one on a mock transport."""
    return CyberMedicoClient(load_config())


async def _call(operation):
    """Runs one backend call and turns its failures into messages for the agent."""
    try:
        async with get_client() as client:
            return await operation(client)
    except (ConfigError, BackendError) as err:
        raise ToolError(str(err)) from None


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=True, idempotentHint=True))
async def list_doctors(
    available: Annotated[
        bool | None,
        Field(description="true: only doctors who take new consultations; false: only those who don't; omit for all"),
    ] = None,
) -> list[dict[str, Any]]:
    """List CyberMedico doctors with id, name, specialization, workplace, availability and provision.

    Read only. Use it to find a doctor's id before changing them. provision is the
    platform's share in percent, or null when the doctor has no financial details.
    """
    doctors = await _call(lambda client: client.list_doctors())
    if available is None:
        return doctors

    return [doctor for doctor in doctors if doctor.get("available") is available]


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=False, destructiveHint=False, idempotentHint=True))
async def set_doctor_availability(
    doctor_id: DoctorId,
    available: Annotated[bool, Field(description="true: the doctor takes new consultations; false: they don't")],
) -> dict[str, Any]:
    """Set whether a doctor takes new consultations. Changes data in CyberMedico.

    An unavailable doctor disappears from the public list and the order forms;
    existing consultations stay as they are. Returns the doctor after the change.
    """
    return await _call(lambda client: client.set_availability(doctor_id, available))


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=False, destructiveHint=False, idempotentHint=False))
async def change_doctor_provision(
    doctor_id: DoctorId,
    provision: Annotated[
        int,
        Field(
            ge=MIN_PROVISION,
            le=MAX_PROVISION,
            strict=True,
            description="The new provision in percent, a whole number from 0 to 100",
        ),
    ],
    reason: Annotated[
        str,
        StringConstraints(strip_whitespace=True, min_length=1, max_length=MAX_REASON_LENGTH),
        Field(description="Why the provision changes (1-1000 characters); the doctor receives it by email"),
    ],
) -> dict[str, Any]:
    """Change a doctor's provision. Changes data in CyberMedico and emails the doctor.

    Only doctors with financial details (provision not null in list_doctors) have a
    provision to change. Returns the doctor after the change.
    """
    return await _call(lambda client: client.change_provision(doctor_id, provision, reason))


@mcp.resource(
    "cybermedico://data-model",
    name="data-model",
    title="CyberMedico data model",
    description="Tables, fields and relations of CyberMedico (docs/03-podatkovni-model.md, in Slovenian)",
    mime_type="text/markdown",
)
def data_model() -> str:
    return DATA_MODEL_PATH.read_text(encoding="utf-8")


if __name__ == "__main__":
    mcp.run()
