package html

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestDashboardShowsProvisionReadOnly(t *testing.T) {
	tests := []struct {
		name    string
		data    DashboardData
		want    []string
		notWant []string
	}{
		{
			name:    "doctor sees their provision",
			data:    DashboardData{ShowProvision: true, Provision: "20 %"},
			want:    []string{"Your provision", "20 %", "Set by the administrator"},
			notWant: []string{"/provision", "Change provision"},
		},
		{
			name:    "doctor without financial details",
			data:    DashboardData{ShowProvision: true, Provision: "Not set"},
			want:    []string{"Your provision", "Not set"},
			notWant: []string{"/provision"},
		},
		{
			name:    "admin sees no provision panel",
			data:    DashboardData{ShowProvision: false, Provision: "20 %"},
			notWant: []string{"Your provision", "20 %"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buff bytes.Buffer
			if err := Dashboard(tt.data, nil).Render(context.Background(), &buff); err != nil {
				t.Fatalf("Dashboard(%+v).Render() error = %v", tt.data, err)
			}
			html := buff.String()

			for _, s := range tt.want {
				if !strings.Contains(html, s) {
					t.Errorf("Dashboard(%+v) does not contain %q", tt.data, s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(html, s) {
					t.Errorf("Dashboard(%+v) contains %q", tt.data, s)
				}
			}
		})
	}
}
