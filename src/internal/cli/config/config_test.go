package config

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = original

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("failed to read captured output: %v", err)
	}
	return buf.String()
}

func TestRunShowNeverPrintsTheRawToken(t *testing.T) {
	const secretToken = "super-secret-token-value-1234567890"

	output := captureStdout(t, func() {
		err := RunShow("dev", "", []string{"-token", secretToken})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if contains(output, secretToken) {
		t.Fatalf("expected the raw token to never be printed, got:\n%s", output)
	}
	if !contains(output, "-token flag") {
		t.Fatalf("expected the token source to be reported, got:\n%s", output)
	}
	if !contains(output, "Environment:") || !contains(output, "API host:") {
		t.Fatalf("expected the environment and host to be reported, got:\n%s", output)
	}
}

func TestRunShowReportsNoTokenWhenNoneResolves(t *testing.T) {
	t.Setenv("HAZELMERE_API_TOKEN_DEV", "")
	t.Setenv("HAZELMERE_API_TOKEN", "")

	dir := t.TempDir()
	missingConfig := dir + "/does-not-exist.json"

	output := captureStdout(t, func() {
		err := RunShow("dev", missingConfig, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if !contains(output, "Token source: none") {
		t.Fatalf("expected no token source to be reported, got:\n%s", output)
	}
}

func TestMaskTokenNeverReturnsTheRawToken(t *testing.T) {
	tests := []string{"", "short", "a-much-longer-token-value-that-should-be-masked"}

	for _, token := range tests {
		masked := maskToken(token)
		if token != "" && contains(masked, token) {
			t.Fatalf("expected the masked token to not contain the raw token %q, got %q", token, masked)
		}
	}
}

func contains(haystack string, needle string) bool {
	return len(needle) == 0 || indexOf(haystack, needle) >= 0
}

func indexOf(haystack string, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
