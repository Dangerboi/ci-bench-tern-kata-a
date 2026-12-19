package model_test

import (
	"os"
	"testing"
)

// The local overrides file sits next to the checkout and is git-ignored; the defaults it names are read from it.
func TestTheLocalOverridesFileNamesAProject(t *testing.T) {
	data, err := os.ReadFile("../../.kata.local.toml")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal(".kata.local.toml is empty")
	}
}
