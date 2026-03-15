package version

import "testing"

func TestResolvePrefersInjectedVersion(t *testing.T) {
	t.Parallel()

	got := Resolve("v1.2.3", []BuildSetting{
		{Key: "vcs.revision", Value: "abcdef1234567890fedcba9876543210abcdef12"},
	})

	if got != "workboard v1.2.3" {
		t.Fatalf("expected injected version to win, got %q", got)
	}
}

func TestResolveFallsBackToShortRevision(t *testing.T) {
	t.Parallel()

	got := Resolve("", []BuildSetting{
		{Key: "vcs.revision", Value: "abcdef1234567890fedcba9876543210abcdef12"},
	})

	if got != "workboard abcdef123456" {
		t.Fatalf("expected short revision fallback, got %q", got)
	}
}

func TestResolveFallsBackToDev(t *testing.T) {
	t.Parallel()

	got := Resolve("", nil)
	if got != "workboard dev" {
		t.Fatalf("expected dev fallback, got %q", got)
	}
}
