//go:build windows

package runner

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunSuccess(t *testing.T) {
	var buf bytes.Buffer
	res := Run(context.Background(), "cmd.exe", []string{"/c", "echo hello"}, &buf)
	if !res.Success {
		t.Fatalf("expected success, got err=%v", res.Error)
	}
	if !strings.Contains(buf.String(), "hello") {
		t.Fatalf("output = %q, want contains hello", buf.String())
	}
	if res.Duration <= 0 {
		t.Fatalf("duration = %v, want > 0", res.Duration)
	}
}

func TestRunTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	var buf bytes.Buffer
	res := Run(ctx, "cmd.exe", []string{"/c", "ping", "-n", "10", "127.0.0.1"}, &buf)
	if res.Success || !res.Stopped {
		t.Fatalf("expected stopped, got success=%v stopped=%v err=%v", res.Success, res.Stopped, res.Error)
	}
}
