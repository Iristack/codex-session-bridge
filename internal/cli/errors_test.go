package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWrappedErrors(t *testing.T) {
	for _, tc := range []struct {
		cause error
		code  int
	}{
		{errors.New("SECRET"), 1}, {errOutput, 1}, {errUsage, 2}, {errFormat, 2}, {errLevel, 2}, {context.Canceled, 130},
	} {
		code, msg := classify(fmt.Errorf("SECRET: %w", tc.cause))
		if code != tc.code || msg == "" || strings.Contains(msg, "SECRET") {
			t.Errorf("%v: %d %q", tc.cause, code, msg)
		}
	}
}
