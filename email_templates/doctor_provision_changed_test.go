package email_templates

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestDoctorProvisionChangedEmail(t *testing.T) {
	tests := []struct {
		name    string
		change  ProvisionChange
		want    []string
		notWant []string
	}{
		{
			name: "shows both provisions, the reason and the link",
			change: ProvisionChange{
				DoctorName:   "Dr. Emily Carter",
				OldProvision: 20,
				NewProvision: 25,
				Reason:       "New contract terms",
				Link:         "https://cybermedico.test/dashboard",
			},
			want: []string{
				"Dr. Emily Carter",
				"20 %",
				"25 %",
				"New contract terms",
				`href="https://cybermedico.test/dashboard"`,
				"Your provision has been changed",
			},
		},
		{
			name: "escapes the reason",
			change: ProvisionChange{
				DoctorName:   "Dr. Emily Carter",
				OldProvision: 20,
				NewProvision: 0,
				Reason:       "<script>alert(1)</script>",
				Link:         "https://cybermedico.test/dashboard",
			},
			want:    []string{"&lt;script&gt;", "0 %"},
			notWant: []string{"<script>alert(1)</script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buff bytes.Buffer
			if err := DoctorProvisionChanged(tt.change).Render(context.Background(), &buff); err != nil {
				t.Fatalf("DoctorProvisionChanged(%+v) render error: %v", tt.change, err)
			}
			html := buff.String()

			for _, s := range tt.want {
				if !strings.Contains(html, s) {
					t.Errorf("DoctorProvisionChanged(%+v) does not contain %q", tt.change, s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(html, s) {
					t.Errorf("DoctorProvisionChanged(%+v) contains %q", tt.change, s)
				}
			}
		})
	}
}
