package version

import "testing"

func TestVersionDefaults(t *testing.T) {
	// Without ldflags injection these should be the dev defaults.
	if Version == "" {
		t.Error("Version should not be empty")
	}
	if BuildTime == "" {
		t.Error("BuildTime should not be empty")
	}
}
