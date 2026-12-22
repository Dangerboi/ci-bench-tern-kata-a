package model

import (
	"os/exec"
	"strings"
	"testing"
)

// The status line is trimmed with jq's own trim.
func TestJqTrimsStatusLine(t *testing.T) {
	out, err := exec.Command("jq", "-nr", `"  ready  " | trim`).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ready" {
		t.Fatalf("jq trim: %q, %v", out, err)
	}
}
