package html

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"cybermedico/authorization"
	herrors "cybermedico/cmd/cybermedico/api/errors"
	"cybermedico/cmd/cybermedico/api/log"
	api "cybermedico/cmd/cybermedico/ogen"
	"cybermedico/workers"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// DoctorsHandler backs the admin pages that list every doctor, switch their
// availability for new consultations (spec 001) and change their provision
// (spec 002).
type DoctorsHandler struct {
	authService *AuthService
	db          *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
}

func NewDoctorsHandler(authService *AuthService, db *pgxpool.Pool, riverClient *river.Client[pgx.Tx]) DoctorsHandler {
	return DoctorsHandler{
		authService: authService,
		db:          db,
		riverClient: riverClient,
	}
}

// DoctorRow is one doctor on the admin doctors page.
type DoctorRow struct {
	ID             string
	DisplayName    string
	Specialization string
	Workplace      string
	Available      bool
	// Provision is nil when the doctor has no financial details.
	Provision *int
}

// maxProvisionReasonLength limits the reason for a provision change, in characters.
const maxProvisionReasonLength = 1000

// provisionErrors holds one message per field of the change provision form;
// empty means the field is valid.
type provisionErrors struct {
	Provision string
	Reason    string
}

func (e provisionErrors) any() bool {
	return e.Provision != "" || e.Reason != ""
}

// ProvisionForm backs the change provision page.
type ProvisionForm struct {
	DoctorID         string
	DoctorName       string
	CurrentProvision int
	// Provision and Reason are kept as typed, so the form shows them again
	// next to the messages after a refused change.
	Provision string
	Reason    string
	Errors    provisionErrors
}

// validateProvisionChange trims both fields and parses the provision as a whole
// number between 0 and 100. It returns the values to save and a message for
// each invalid field, so the admin sees every problem at once.
func validateProvisionChange(provision, reason string) (int, string, provisionErrors) {
	var errs provisionErrors

	value, err := strconv.Atoi(strings.TrimSpace(provision))
	if err != nil || value < 0 || value > 100 {
		errs.Provision = "Provision must be a whole number between 0 and 100"
	}

	reason = strings.TrimSpace(reason)
	switch {
	case reason == "":
		errs.Reason = "A reason is required"
	case utf8.RuneCountInString(reason) > maxProvisionReasonLength:
		errs.Reason = fmt.Sprintf("Reason can have at most %d characters", maxProvisionReasonLength)
	}

	return value, reason, errs
}

// formatProvision shows a provision as "20 %", or "Not set" when the doctor has
// no financial details.
func formatProvision(provision *int) string {
	if provision == nil {
		return "Not set"
	}

	return strconv.Itoa(*provision) + " %"
}

// availabilityLabel is the status shown next to a doctor.
func availabilityLabel(available bool) string {
	if available {
		return "Available"
	}

	return "Unavailable"
}

// availabilityAction returns the toggle button's text and the value it sends.
// The button sends the state it wants rather than asking for a flip, so a double
// click or a second tab can't switch the doctor back by accident.
func availabilityAction(available bool) (label, next string) {
	if available {
		return "Mark unavailable", "false"
	}

	return "Mark available", "true"
}

// DoctorsForm lists every doctor, available or not, ordered by name.
func (h DoctorsHandler) DoctorsForm(ctx context.Context) (api.DoctorsFormRes, error) {
	allowed, err := h.authService.IsAllowed(ctx, "doctors_form", authorization.Target{})
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, herrors.HtmlError{
			Code:       http.StatusForbidden,
			Msg:        "You are not allowed to manage doctors",
			ButtonLink: "/dashboard",
		}
	}

	// LEFT JOIN: a doctor without financial details is still listed.
	rows, err := h.db.Query(ctx, `
		SELECT p.id, p.display_name, p.specialization, p.workplace, p.available, f.provision
		FROM doctor_profile p
		LEFT JOIN doctor_financials f ON f.doctor_id = p.id
		ORDER BY p.display_name, p.id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query doctors: %w", err)
	}

	doctors, err := pgx.CollectRows(rows, pgx.RowToStructByName[DoctorRow])
	if err != nil {
		return nil, fmt.Errorf("failed to read doctors: %w", err)
	}

	var buff bytes.Buffer

	return &api.R200{Data: &buff}, DoctorsPage(doctors).Render(ctx, &buff)
}

// DoctorAvailabilitySubmit sets whether a doctor takes new consultations. The
// public list, the profile and the order forms already show only available
// doctors; existing consultations are left as they are.
func (h DoctorsHandler) DoctorAvailabilitySubmit(ctx context.Context, request *api.DoctorAvailabilitySubmitReq, params api.DoctorAvailabilitySubmitParams) (api.DoctorAvailabilitySubmitRes, error) {
	// Checked before the lookup, so a doctor can't tell which IDs exist.
	allowed, err := h.authService.IsAllowed(ctx, "change_doctor_availability", authorization.Target{})
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, herrors.HtmlError{
			Code:       http.StatusForbidden,
			Msg:        "You are not allowed to change a doctor's availability",
			ButtonLink: "/dashboard",
		}
	}

	tag, err := h.db.Exec(ctx, `
		UPDATE doctor_profile
		SET available = @available
		WHERE id = @id
	`, pgx.NamedArgs{
		"id":        params.ID.String(),
		"available": request.Available,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update doctor availability: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, herrors.HtmlError{
			Code:       http.StatusNotFound,
			Msg:        "Doctor not found",
			ButtonLink: "/doctors",
		}
	}

	return &api.R303{Location: api.NewOptString("/doctors")}, nil
}

// errProvisionNotAllowed is returned to everyone but the admin, before any lookup.
var errProvisionNotAllowed = herrors.HtmlError{
	Code:       http.StatusForbidden,
	Msg:        "You are not allowed to change a doctor's provision",
	ButtonLink: "/dashboard",
}

// errProvisionDoctorNotFound covers both an unknown doctor and one without
// financial details: there is no provision to change.
var errProvisionDoctorNotFound = herrors.HtmlError{
	Code:       http.StatusNotFound,
	Msg:        "Doctor not found",
	ButtonLink: "/doctors",
}

// DoctorProvisionForm shows the form to change a doctor's provision.
func (h DoctorsHandler) DoctorProvisionForm(ctx context.Context, params api.DoctorProvisionFormParams) (api.DoctorProvisionFormRes, error) {
	allowed, err := h.authService.IsAllowed(ctx, "change_provision", authorization.Target{})
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, errProvisionNotAllowed
	}

	form := ProvisionForm{DoctorID: params.ID.String()}
	err = h.db.QueryRow(ctx, `
		SELECT p.display_name, f.provision
		FROM doctor_financials f
		JOIN doctor_profile p ON p.id = f.doctor_id
		WHERE f.doctor_id = @id
	`, pgx.NamedArgs{"id": form.DoctorID}).Scan(&form.DoctorName, &form.CurrentProvision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errProvisionDoctorNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query doctor provision: %w", err)
	}

	var buff bytes.Buffer

	return &api.R200{Data: &buff}, DoctorProvisionPage(form).Render(ctx, &buff)
}

// DoctorProvisionSubmit changes a doctor's provision and queues the email that
// tells them, in one transaction: either both happen or neither. A refused
// value shows the form again with messages and saves nothing.
func (h DoctorsHandler) DoctorProvisionSubmit(ctx context.Context, request *api.DoctorProvisionSubmitReq, params api.DoctorProvisionSubmitParams) (api.DoctorProvisionSubmitRes, error) {
	// Checked before the lookup, so a doctor can't tell which IDs exist.
	allowed, err := h.authService.IsAllowed(ctx, "change_provision", authorization.Target{})
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, errProvisionNotAllowed
	}

	doctorID := params.ID.String()
	provision, reason, errs := validateProvisionChange(request.Provision.Or(""), request.Reason.Or(""))

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Logger.ErrorContext(ctx, "failed to rollback transaction", "error", err)
		}
	}()

	// The lock makes two changes at the same time run one after the other, so
	// each email names the provision it replaced.
	var doctorName string
	var oldProvision int
	err = tx.QueryRow(ctx, `
		SELECT p.display_name, f.provision
		FROM doctor_financials f
		JOIN doctor_profile p ON p.id = f.doctor_id
		WHERE f.doctor_id = @id
		FOR UPDATE OF f
	`, pgx.NamedArgs{"id": doctorID}).Scan(&doctorName, &oldProvision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errProvisionDoctorNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to lock doctor provision: %w", err)
	}

	if errs.any() {
		// Nothing was written; the deferred rollback ends the transaction.
		var buff bytes.Buffer

		return &api.R200{Data: &buff}, DoctorProvisionPage(ProvisionForm{
			DoctorID:         doctorID,
			DoctorName:       doctorName,
			CurrentProvision: oldProvision,
			Provision:        request.Provision.Or(""),
			Reason:           request.Reason.Or(""),
			Errors:           errs,
		}).Render(ctx, &buff)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE doctor_financials
		SET provision = @provision, provision_change_reason = @reason
		WHERE doctor_id = @id
	`, pgx.NamedArgs{
		"id":        doctorID,
		"provision": provision,
		"reason":    reason,
	}); err != nil {
		return nil, fmt.Errorf("failed to update doctor provision: %w", err)
	}

	if _, err := h.riverClient.InsertTx(ctx, tx, workers.DoctorProvisionEmailArgs{
		DoctorID:     doctorID,
		OldProvision: oldProvision,
		NewProvision: provision,
		Reason:       reason,
	}, &river.InsertOpts{MaxAttempts: 5}); err != nil {
		return nil, fmt.Errorf("failed to queue provision change email: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit provision change: %w", err)
	}

	return &api.R303{Location: api.NewOptString("/doctors")}, nil
}
