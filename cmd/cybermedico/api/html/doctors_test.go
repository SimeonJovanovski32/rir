package html

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
)

func renderDoctorsPage(t *testing.T, doctors []DoctorRow) string {
	t.Helper()

	var buff bytes.Buffer
	if err := DoctorsPage(doctors).Render(context.Background(), &buff); err != nil {
		t.Fatalf("DoctorsPage.Render() error = %v", err)
	}

	return buff.String()
}

func TestDoctorsPageRendersAllDoctors(t *testing.T) {
	provision := 20
	doctors := []DoctorRow{
		{
			ID:             "22222222-2222-2222-2222-222222222221",
			DisplayName:    "Dr. Emily Carter",
			Specialization: "Cardiology",
			Workplace:      "University Clinic for Cardiology, Skopje",
			Available:      true,
			Provision:      &provision,
		},
		{
			ID:             "22222222-2222-2222-2222-222222222222",
			DisplayName:    "Dr. James Wilson",
			Specialization: "Neurology",
			Workplace:      "University Clinic for Neurology, Skopje",
			Available:      false,
		},
	}

	html := renderDoctorsPage(t, doctors)

	wants := []string{
		"Dr. Emily Carter",
		"Cardiology",
		"University Clinic for Cardiology, Skopje",
		"Dr. James Wilson",
		"Neurology",
		"University Clinic for Neurology, Skopje",
		">Available<",
		">Unavailable<",
		"Mark unavailable",
		"Mark available",
		`action="/doctors/22222222-2222-2222-2222-222222222221/availability"`,
		`action="/doctors/22222222-2222-2222-2222-222222222222/availability"`,
		"<th>Provision</th>",
		"20 %",
		`href="/doctors/22222222-2222-2222-2222-222222222221/provision"`,
		"Not set",
	}
	for _, want := range wants {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(html, want) {
				t.Errorf("DoctorsPage() does not contain %q", want)
			}
		})
	}

	// Each form sends the opposite of the doctor's current state.
	forms := []struct {
		name string
		want string
	}{
		{
			"available doctor's form sends available=false",
			`action="/doctors/22222222-2222-2222-2222-222222222221/availability" style="margin: 0;"><input type="hidden" name="available" value="false">`,
		},
		{
			"unavailable doctor's form sends available=true",
			`action="/doctors/22222222-2222-2222-2222-222222222222/availability" style="margin: 0;"><input type="hidden" name="available" value="true">`,
		},
	}
	for _, tt := range forms {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(html, tt.want) {
				t.Errorf("DoctorsPage() does not contain %q", tt.want)
			}
		})
	}

	// A doctor without financial details has no provision to change.
	if notWant := `href="/doctors/22222222-2222-2222-2222-222222222222/provision"`; strings.Contains(html, notWant) {
		t.Errorf("DoctorsPage() contains %q", notWant)
	}
}

func TestDoctorsPageEmpty(t *testing.T) {
	html := renderDoctorsPage(t, nil)

	if !strings.Contains(html, "No doctors yet.") {
		t.Errorf("DoctorsPage(nil) does not contain %q", "No doctors yet.")
	}
	if strings.Contains(html, "<table") {
		t.Errorf("DoctorsPage(nil) should not render a table")
	}
}

func TestAvailabilityLabel(t *testing.T) {
	tests := []struct {
		name      string
		available bool
		want      string
	}{
		{"available doctor", true, "Available"},
		{"unavailable doctor", false, "Unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := availabilityLabel(tt.available); got != tt.want {
				t.Errorf("availabilityLabel(%v) = %q, want %q", tt.available, got, tt.want)
			}
		})
	}
}

func TestAvailabilityAction(t *testing.T) {
	tests := []struct {
		name      string
		available bool
		wantLabel string
		wantNext  string
	}{
		{"available doctor can be marked unavailable", true, "Mark unavailable", "false"},
		{"unavailable doctor can be marked available", false, "Mark available", "true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			label, next := availabilityAction(tt.available)
			if label != tt.wantLabel || next != tt.wantNext {
				t.Errorf("availabilityAction(%v) = (%q, %q), want (%q, %q)",
					tt.available, label, next, tt.wantLabel, tt.wantNext)
			}
		})
	}
}

func TestValidateProvisionChange(t *testing.T) {
	const provisionMsg = "Provision must be a whole number between 0 and 100"
	const reasonMsg = "A reason is required"
	longReasonMsg := fmt.Sprintf("Reason can have at most %d characters", maxProvisionReasonLength)

	tests := []struct {
		name          string
		provision     string
		reason        string
		wantProvision int
		wantReason    string
		wantErrs      provisionErrors
	}{
		{"lowest provision", "0", "New contract", 0, "New contract", provisionErrors{}},
		{"highest provision", "100", "New contract", 100, "New contract", provisionErrors{}},
		{"usual provision", "25", "New contract", 25, "New contract", provisionErrors{}},
		{"spaces are trimmed", " 25 ", "  New contract  ", 25, "New contract", provisionErrors{}},
		{"below zero", "-1", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"above hundred", "101", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"decimal", "12.5", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"empty provision", "", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"not a number", "abc", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"exponent", "1e2", "New contract", 0, "New contract", provisionErrors{Provision: provisionMsg}},
		{"empty reason", "25", "", 25, "", provisionErrors{Reason: reasonMsg}},
		{"only spaces as reason", "25", "   ", 25, "", provisionErrors{Reason: reasonMsg}},
		{"longest reason", "25", strings.Repeat("ž", maxProvisionReasonLength), 25, strings.Repeat("ž", maxProvisionReasonLength), provisionErrors{}},
		{"too long reason", "25", strings.Repeat("ž", maxProvisionReasonLength+1), 25, strings.Repeat("ž", maxProvisionReasonLength+1), provisionErrors{Reason: longReasonMsg}},
		{"both invalid", "12.5", "", 0, "", provisionErrors{Provision: provisionMsg, Reason: reasonMsg}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provision, reason, errs := validateProvisionChange(tt.provision, tt.reason)
			if errs != tt.wantErrs {
				t.Fatalf("validateProvisionChange(%q, %q) errors = %+v, want %+v", tt.provision, tt.reason, errs, tt.wantErrs)
			}
			if errs.any() != (tt.wantErrs != provisionErrors{}) {
				t.Errorf("validateProvisionChange(%q, %q) errors.any() = %v", tt.provision, tt.reason, errs.any())
			}
			if errs.Provision == "" && provision != tt.wantProvision {
				t.Errorf("validateProvisionChange(%q, %q) provision = %d, want %d", tt.provision, tt.reason, provision, tt.wantProvision)
			}
			if reason != tt.wantReason {
				t.Errorf("validateProvisionChange(%q, %q) reason = %q, want %q", tt.provision, tt.reason, reason, tt.wantReason)
			}
		})
	}
}

func TestCheckProvisionChange(t *testing.T) {
	const provisionMsg = "Provision must be a whole number between 0 and 100"
	const reasonMsg = "A reason is required"
	longReasonMsg := fmt.Sprintf("Reason can have at most %d characters", maxProvisionReasonLength)

	tests := []struct {
		name       string
		provision  int
		reason     string
		wantReason string
		wantErrs   provisionErrors
	}{
		{"lowest provision", 0, "New contract", "New contract", provisionErrors{}},
		{"highest provision", 100, "New contract", "New contract", provisionErrors{}},
		{"usual provision", 25, "New contract", "New contract", provisionErrors{}},
		{"reason is trimmed", 25, "  New contract  ", "New contract", provisionErrors{}},
		{"below zero", -1, "New contract", "New contract", provisionErrors{Provision: provisionMsg}},
		{"above hundred", 101, "New contract", "New contract", provisionErrors{Provision: provisionMsg}},
		{"empty reason", 25, "", "", provisionErrors{Reason: reasonMsg}},
		{"only spaces as reason", 25, "   ", "", provisionErrors{Reason: reasonMsg}},
		{"longest reason", 25, strings.Repeat("ž", maxProvisionReasonLength), strings.Repeat("ž", maxProvisionReasonLength), provisionErrors{}},
		{"too long reason", 25, strings.Repeat("ž", maxProvisionReasonLength+1), strings.Repeat("ž", maxProvisionReasonLength+1), provisionErrors{Reason: longReasonMsg}},
		{"both invalid", 101, " ", "", provisionErrors{Provision: provisionMsg, Reason: reasonMsg}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, errs := checkProvisionChange(tt.provision, tt.reason)
			if errs != tt.wantErrs {
				t.Fatalf("checkProvisionChange(%d, %q) errors = %+v, want %+v", tt.provision, tt.reason, errs, tt.wantErrs)
			}
			if reason != tt.wantReason {
				t.Errorf("checkProvisionChange(%d, %q) reason = %q, want %q", tt.provision, tt.reason, reason, tt.wantReason)
			}
		})
	}
}

func TestFormatProvision(t *testing.T) {
	twenty, zero := 20, 0

	tests := []struct {
		name      string
		provision *int
		want      string
	}{
		{"usual provision", &twenty, "20 %"},
		{"zero provision", &zero, "0 %"},
		{"no financial details", nil, "Not set"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatProvision(tt.provision); got != tt.want {
				t.Errorf("formatProvision(%v) = %q, want %q", tt.provision, got, tt.want)
			}
		})
	}
}

func renderDoctorProvisionPage(t *testing.T, form ProvisionForm) string {
	t.Helper()

	var buff bytes.Buffer
	if err := DoctorProvisionPage(form).Render(context.Background(), &buff); err != nil {
		t.Fatalf("DoctorProvisionPage.Render() error = %v", err)
	}

	return buff.String()
}

func TestDoctorProvisionPage(t *testing.T) {
	base := ProvisionForm{
		DoctorID:         "22222222-2222-2222-2222-222222222221",
		DoctorName:       "Dr. Emily Carter",
		CurrentProvision: 20,
	}

	withErrors := base
	withErrors.Provision = "12.5"
	withErrors.Reason = ""
	withErrors.Errors = provisionErrors{
		Provision: "Provision must be a whole number between 0 and 100",
		Reason:    "A reason is required",
	}

	keepsReason := base
	keepsReason.Provision = "101"
	keepsReason.Reason = "New contract terms"
	keepsReason.Errors = provisionErrors{Provision: "Provision must be a whole number between 0 and 100"}

	tests := []struct {
		name    string
		form    ProvisionForm
		want    []string
		notWant []string
	}{
		{
			name: "empty form",
			form: base,
			want: []string{
				"Dr. Emily Carter",
				"Current provision: <strong>20 %</strong>",
				`action="/doctors/22222222-2222-2222-2222-222222222221/provision"`,
				`name="provision"`,
				`name="reason"`,
				"Save and submit",
				"The doctor will be notified by email.",
			},
			notWant: []string{`aria-invalid`},
		},
		{
			name: "both fields refused",
			form: withErrors,
			want: []string{
				`value="12.5"`,
				"Provision must be a whole number between 0 and 100",
				"A reason is required",
				`aria-invalid="true"`,
			},
		},
		{
			name: "typed reason is kept after an error",
			form: keepsReason,
			want: []string{
				`value="101"`,
				">New contract terms</textarea>",
				"Provision must be a whole number between 0 and 100",
			},
			notWant: []string{"A reason is required"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := renderDoctorProvisionPage(t, tt.form)

			for _, s := range tt.want {
				if !strings.Contains(html, s) {
					t.Errorf("DoctorProvisionPage(%+v) does not contain %q", tt.form, s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(html, s) {
					t.Errorf("DoctorProvisionPage(%+v) contains %q", tt.form, s)
				}
			}
		})
	}

	t.Run("both fields are marked invalid", func(t *testing.T) {
		html := renderDoctorProvisionPage(t, withErrors)
		if got := strings.Count(html, `aria-invalid="true"`); got != 2 {
			t.Errorf("DoctorProvisionPage() has %d invalid fields, want 2", got)
		}
	})
}
