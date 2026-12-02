package workers

import (
	"context"
	"errors"
	"fmt"

	"cybermedico/cmd/cybermedico/api/log"
	"cybermedico/cmd/cybermedico/email"
	"cybermedico/email_templates"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// DoctorProvisionEmailArgs tells a doctor their provision was changed. It is
// enqueued in the same transaction as the change. Unlike the patient emails it
// carries the change itself, so two quick changes send two emails that each
// describe their own change rather than the latest state twice.
type DoctorProvisionEmailArgs struct {
	DoctorID     string `json:"doctor_id"`
	OldProvision int    `json:"old_provision"`
	NewProvision int    `json:"new_provision"`
	Reason       string `json:"reason"`
}

func (DoctorProvisionEmailArgs) Kind() string { return "doctor_provision_email" }

type DoctorProvisionEmailWorker struct {
	river.WorkerDefaults[DoctorProvisionEmailArgs]
	db           *pgxpool.Pool
	emailService email.Service
	baseURL      string
	logger       *log.LoggerType
}

// NewDoctorProvisionEmailWorker builds the worker; baseURL is the app's public
// origin, for the link to the doctor's dashboard.
func NewDoctorProvisionEmailWorker(db *pgxpool.Pool, emailService email.Service, baseURL string, logger *log.LoggerType) *DoctorProvisionEmailWorker {
	return &DoctorProvisionEmailWorker{
		db:           db,
		emailService: emailService,
		baseURL:      baseURL,
		logger:       logger,
	}
}

func (w *DoctorProvisionEmailWorker) Work(ctx context.Context, job *river.Job[DoctorProvisionEmailArgs]) error {
	var doctorName, doctorEmail string
	err := w.db.QueryRow(ctx, `
		SELECT p.display_name, u.email
		FROM doctor_profile p
		JOIN users u ON u.id = p.id
		WHERE p.id = @id
	`, pgx.NamedArgs{"id": job.Args.DoctorID}).Scan(&doctorName, &doctorEmail)
	if errors.Is(err, pgx.ErrNoRows) {
		// The doctor was deleted; retrying can't help.
		return river.JobCancel(fmt.Errorf("doctor %s not found: %w", job.Args.DoctorID, err))
	}
	if err != nil {
		return fmt.Errorf("failed to query doctor: %w", err)
	}

	if err := w.emailService.Send(ctx,
		[]email.EmailAddress{{Name: doctorName, Email: doctorEmail}},
		"Your provision has been changed",
		email_templates.DoctorProvisionChanged(email_templates.ProvisionChange{
			DoctorName:   doctorName,
			OldProvision: job.Args.OldProvision,
			NewProvision: job.Args.NewProvision,
			Reason:       job.Args.Reason,
			Link:         w.baseURL + "/dashboard",
		}),
	); err != nil {
		w.logger.Error("failed to send provision change email", "error", err, "doctor_id", job.Args.DoctorID)

		return fmt.Errorf("failed to send provision change email: %w", err)
	}

	// The reason is left out of the log on purpose.
	w.logger.Info("provision change email sent", "doctor_id", job.Args.DoctorID)

	return nil
}
