package html

import (
	"context"
	"strings"
	"testing"
)

func TestCheckAgentAPIKey(t *testing.T) {
	key := strings.Repeat("a1", 32) // 64 characters, like openssl rand -hex 32
	shortKey := strings.Repeat("b", MinAgentAPIKeyLength-1)

	tests := []struct {
		name       string
		configured string
		provided   string
		want       bool
	}{
		{"matching key", key, key, true},
		{"shortest allowed key", key[:MinAgentAPIKeyLength], key[:MinAgentAPIKeyLength], true},
		{"wrong key", key, strings.Repeat("c3", 32), false},
		{"empty provided key", key, "", false},
		{"prefix of the key", key, key[:len(key)-1], false},
		{"key with extra characters", key, key + "0", false},
		{"different case", key, strings.ToUpper(key), false},
		{"no key configured", "", "", false},
		{"no key configured, something provided", "", key, false},
		{"configured key too short", shortKey, shortKey, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkAgentAPIKey(tt.configured, tt.provided); got != tt.want {
				t.Errorf("checkAgentAPIKey(%d chars, %d chars) = %v, want %v", len(tt.configured), len(tt.provided), got, tt.want)
			}
		})
	}
}

func TestCallerFromContext(t *testing.T) {
	// No session manager: an agent caller must be resolved without a session.
	as := &AuthService{}

	caller := as.callerFromContext(withAgentCaller(context.Background()))
	if caller.Role != "agent" || caller.UserID != "" {
		t.Errorf("callerFromContext(agent context) = %+v, want role agent without user", caller)
	}

	if isAgentCaller(context.Background()) {
		t.Error("isAgentCaller(empty context) = true, want false")
	}
}
