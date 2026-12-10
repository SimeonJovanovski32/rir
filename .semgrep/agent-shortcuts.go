// Semgrep test cases for .semgrep/agent-shortcuts.yml (not compiled: Go ignores dot directories).
package tests

import (
	"fmt"
	"os"
	"testing"
)

func emptyErr() {
	_, err := os.Open("x")
	// ruleid: go-empty-error-handling
	if err != nil {
	}

	// ruleid: go-empty-error-handling
	if _, err := os.Open("y"); err != nil {
	}

	// ruleid: go-empty-error-handling
	if err := os.Remove("z"); err != nil {
	}

	// ok: go-empty-error-handling
	if err != nil {
		fmt.Println(err)
	}
}

func unfinished() error {
	// ruleid: go-panic-not-implemented
	panic("not implemented")
}

func unfinishedTodo() {
	// ruleid: go-panic-not-implemented
	panic("TODO: wire up signing")
}

func realPanic() {
	// ok: go-panic-not-implemented
	panic("unreachable: invalid state")
}

func TestSkipped(t *testing.T) {
	// ruleid: go-test-skip
	t.Skip("flaky")
}

func TestSkippedf(t *testing.T) {
	// ruleid: go-test-skip
	t.Skipf("broken on %s", "ci")
}

func TestOK(t *testing.T) {
	// ok: go-test-skip
	t.Log("runs")
}
