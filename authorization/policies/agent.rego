package policies

# Operations of the JSON API for coding agents (spec 003). Only the "agent"
# role, which the agent API key grants, may use them; sessions never do.
agent_operations := [
	"agent_list_doctors",
	"agent_set_doctor_availability",
	"agent_change_doctor_provision",
]

allow if {
	input.operation_id in agent_operations
	input.caller.Role == "agent"
}
