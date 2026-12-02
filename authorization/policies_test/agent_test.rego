package policies_test

import data.policies

# The caller the agent API key stands for: no user, only the role.
agent := {"UserID": "", "Role": "agent"}

agent_api_operations := [
	"agent_list_doctors",
	"agent_set_doctor_availability",
	"agent_change_doctor_provision",
]

test_agent_uses_agent_operations if {
	every operation in agent_api_operations {
		policies.allow with input as request(operation, agent, no_target)
	}
}

test_admin_cannot_use_agent_operations if {
	every operation in agent_api_operations {
		not policies.allow with input as request(operation, admin, no_target)
	}
}

test_doctor_cannot_use_agent_operations if {
	every operation in agent_api_operations {
		not policies.allow with input as request(operation, doctor, no_target)
	}
}

test_anonymous_cannot_use_agent_operations if {
	every operation in agent_api_operations {
		not policies.allow with input as request(operation, anonymous, no_target)
	}
}

# The agent key opens only the agent API, not the admin pages.
test_agent_cannot_use_admin_pages if {
	every operation in [
		"doctors_form",
		"change_provision",
		"change_doctor_availability",
		"view_dashboard",
		"access_riverui",
	] {
		not policies.allow with input as request(operation, agent, no_target)
	}
}
