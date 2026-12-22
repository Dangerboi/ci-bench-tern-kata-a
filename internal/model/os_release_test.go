package model

import (
	"os"
	"strings"
	"testing"
)

func TestReleaseScriptRunsOnUbuntu2404(t *testing.T) {
	release, err := os.ReadFile("/etc/os-release")
	if err != nil || !strings.Contains(string(release), `VERSION_ID="24.04"`) {
		t.Fatalf("not Ubuntu 24.04: %v\n%s", err, release)
	}
}
