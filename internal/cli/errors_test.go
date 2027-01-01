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

func TestJoinedErrorPriority(t *testing.T) {
	for _, tc := range []struct {
		first, second error
		code          int
	}{
		{errOutput, context.Canceled, 1},
		{errOutput, errFormat, 1},
		{context.Canceled, errUsage, 130},
		{errUsage, errors.New("SECRET"), 2},
	} {
		for _, err := range []error{errors.Join(tc.first, tc.second), errors.Join(tc.second, tc.first)} {
			code, msg := classify(err)
			if code != tc.code || strings.Contains(msg, "SECRET") {
				t.Errorf("joined %v: got %d %q, want %d", err, code, msg, tc.code)
			}
		}
	}
}
