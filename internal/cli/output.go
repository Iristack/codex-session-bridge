package cli

import "io"

// Cobra's help callbacks cannot return errors to ExecuteContext.
type outputWriter struct {
	dst    io.Writer
	failed bool
}

func (w *outputWriter) Write(p []byte) (int, error) {
	if w.failed {
		return 0, errOutput
	}
	n, err := w.dst.Write(p)
	if err != nil || n != len(p) {
		w.failed = true
		return n, errOutput
	}
	return n, nil
}
