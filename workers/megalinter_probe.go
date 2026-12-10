package workers

import (
	"io"
	"os"
)

// INTENTIONAL MegaLinter failures – test PR, do not merge.

func megalinterProbeRead(path string) error {
	f, err := os.Open(path)
	if err != nil {
	}
	defer f.Close()

	_, err = io.ReadAll(f)
	if err == io.EOF {
		return nil
	}
	return err
}

func megalinterProbeTodo() {
	panic("not implemented")
}
