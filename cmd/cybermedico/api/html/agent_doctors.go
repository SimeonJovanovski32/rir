package html

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cybermedico/authorization"
	"cybermedico/cmd/cybermedico/api/util"
	api "cybermedico/cmd/cybermedico/ogen"

	"github.com/google/uuid"
)

// The JSON API for coding agents (spec 003), used by the CyberMedico MCP server.
// Callers come in with the agent API key (HandleAgentApiKey) and the Rego
// policies allow these operations only to the agent role. Reading and changing
// doctors goes through the same helpers as the admin pages, so the checks and
// the provision change email are the same.

const (
	agentErrForbidden      = "forbidden"
	agentErrDoctorNotFound = "doctor not found"
)

// toAgentDoctor turns a doctor row into the JSON the agent API returns.
func toAgentDoctor(d DoctorRow) (api.AgentDoctor, error) {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return api.AgentDoctor{}, fmt.Errorf("failed to parse doctor id: %w", err)
	}

	doctor := api.AgentDoctor{
		ID:             id,
		Name:           d.DisplayName,
		Specialization: d.Specialization,
		Workplace:      d.Workplace,
		Available:      d.Available,
	}
	if d.Provision == nil {
		doctor.Provision.SetToNull()
	} else {
		doctor.Provision = api.NewNilInt(*d.Provision)
	}

	return doctor, nil
}

// provisionErrorMessage joins the messages the admin form shows next to its
// fields into one error for the agent.
func provisionErrorMessage(errs provisionErrors) string {
	var msgs []string
	for _, msg := range []string{errs.Provision, errs.Reason} {
		if msg != "" {
			msgs = append(msgs, msg)
		}
	}

	return strings.Join(msgs, "; ")
}

// agentAllowed checks the operation with the Rego policies and keeps the
// answers out of caches.
func (h DoctorsHandler) agentAllowed(ctx context.Context, operationID string) (bool, error) {
	if w := util.ResponseFromContext(ctx); w != nil {
		w.Header().Set("Cache-Control", "no-store")
	}

	return h.authService.IsAllowed(ctx, operationID, authorization.Target{})
}

// agentDoctor reads a doctor after a change, for the response.
func (h DoctorsHandler) agentDoctor(ctx context.Context, id string) (*api.AgentDoctor, error) {
	row, err := h.getDoctor(ctx, id)
	if err != nil {
		return nil, err
	}

	doctor, err := toAgentDoctor(row)
	if err != nil {
		return nil, err
	}

	return &doctor, nil
}

// AgentListDoctors returns every doctor, available or not, ordered by name.
func (h DoctorsHandler) AgentListDoctors(ctx context.Context) (api.AgentListDoctorsRes, error) {
	allowed, err := h.agentAllowed(ctx, "agent_list_doctors")
	if err != nil {
		return nil, err
	}
	if !allowed {
		return &api.AgentListDoctorsForbidden{Error: agentErrForbidden}, nil
	}

	rows, err := h.listDoctors(ctx)
	if err != nil {
		return nil, err
	}

	doctors := make(api.AgentListDoctorsOKApplicationJSON, 0, len(rows))
	for _, row := range rows {
		doctor, err := toAgentDoctor(row)
		if err != nil {
			return nil, err
		}
		doctors = append(doctors, doctor)
	}

	return &doctors, nil
}

// AgentSetDoctorAvailability sets whether a doctor takes new consultations and
// returns the doctor after the change.
func (h DoctorsHandler) AgentSetDoctorAvailability(ctx context.Context, req *api.AgentAvailabilityRequest, params api.AgentSetDoctorAvailabilityParams) (api.AgentSetDoctorAvailabilityRes, error) {
	// Checked before the lookup, so no one else can tell which IDs exist.
	allowed, err := h.agentAllowed(ctx, "agent_set_doctor_availability")
	if err != nil {
		return nil, err
	}
	if !allowed {
		return &api.AgentSetDoctorAvailabilityForbidden{Error: agentErrForbidden}, nil
	}

	id := params.ID.String()
	err = h.setDoctorAvailability(ctx, id, req.Available)
	if errors.Is(err, errDoctorNotFound) {
		return &api.AgentSetDoctorAvailabilityNotFound{Error: agentErrDoctorNotFound}, nil
	}
	if err != nil {
		return nil, err
	}

	return h.agentDoctor(ctx, id)
}

// AgentChangeDoctorProvision changes a doctor's provision with the same checks
// as the admin form and emails the doctor, then returns the doctor.
func (h DoctorsHandler) AgentChangeDoctorProvision(ctx context.Context, req *api.AgentProvisionRequest, params api.AgentChangeDoctorProvisionParams) (api.AgentChangeDoctorProvisionRes, error) {
	// Checked before the lookup, so no one else can tell which IDs exist.
	allowed, err := h.agentAllowed(ctx, "agent_change_doctor_provision")
	if err != nil {
		return nil, err
	}
	if !allowed {
		return &api.AgentChangeDoctorProvisionForbidden{Error: agentErrForbidden}, nil
	}

	reason, errs := checkProvisionChange(req.Provision, req.Reason)
	if errs.any() {
		return &api.AgentChangeDoctorProvisionBadRequest{Error: provisionErrorMessage(errs)}, nil
	}

	id := params.ID.String()
	err = h.saveProvisionChange(ctx, id, req.Provision, reason)
	if errors.Is(err, errDoctorNotFound) {
		return &api.AgentChangeDoctorProvisionNotFound{Error: agentErrDoctorNotFound}, nil
	}
	if err != nil {
		return nil, err
	}

	return h.agentDoctor(ctx, id)
}
