package html

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestToAgentDoctor(t *testing.T) {
	twenty := 20

	tests := []struct {
		name string
		row  DoctorRow
		want string
	}{
		{
			name: "doctor with a provision",
			row: DoctorRow{
				ID:             "22222222-2222-2222-2222-222222222221",
				DisplayName:    "Dr. Emily Carter",
				Specialization: "Cardiology",
				Workplace:      "University Clinic for Cardiology, Skopje",
				Available:      true,
				Provision:      &twenty,
			},
			want: `{"id":"22222222-2222-2222-2222-222222222221","name":"Dr. Emily Carter","specialization":"Cardiology","workplace":"University Clinic for Cardiology, Skopje","available":true,"provision":20}`,
		},
		{
			name: "doctor without financial details",
			row: DoctorRow{
				ID:             "22222222-2222-2222-2222-222222222222",
				DisplayName:    "Dr. James Wilson",
				Specialization: "Neurology",
				Workplace:      "Clinic",
				Available:      false,
			},
			want: `{"id":"22222222-2222-2222-2222-222222222222","name":"Dr. James Wilson","specialization":"Neurology","workplace":"Clinic","available":false,"provision":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doctor, err := toAgentDoctor(tt.row)
			if err != nil {
				t.Fatalf("toAgentDoctor(%s) error = %v", tt.row.ID, err)
			}

			got, err := json.Marshal(&doctor)
			if err != nil {
				t.Fatalf("json.Marshal(%s) error = %v", tt.row.ID, err)
			}
			if string(got) != tt.want {
				t.Errorf("toAgentDoctor(%s) JSON = %s, want %s", tt.row.ID, got, tt.want)
			}
		})
	}
}

func TestToAgentDoctorRejectsBadID(t *testing.T) {
	if _, err := toAgentDoctor(DoctorRow{ID: "not-a-uuid"}); err == nil {
		t.Error("toAgentDoctor(not-a-uuid) error = nil, want an error")
	}
}

func TestProvisionErrorMessage(t *testing.T) {
	tests := []struct {
		name      string
		provision int
		reason    string
		want      string
	}{
		{"provision out of range", 101, "New contract", "Provision must be a whole number between 0 and 100"},
		{"reason missing", 25, " ", "A reason is required"},
		{"both invalid", -1, "", "Provision must be a whole number between 0 and 100; A reason is required"},
		{"too long reason", 25, strings.Repeat("x", maxProvisionReasonLength+1), "Reason can have at most 1000 characters"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := checkProvisionChange(tt.provision, tt.reason)
			if got := provisionErrorMessage(errs); got != tt.want {
				t.Errorf("provisionErrorMessage(%+v) = %q, want %q", errs, got, tt.want)
			}
		})
	}
}
