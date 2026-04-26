package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateTicket(t *testing.T) {
	cases := []struct {
		name    string
		ticket  string
		wantErr bool
	}{
		{"valid numeric", "123456", false},
		{"valid contains hyphen", "123-5", false},
		{"valid contains numeric, hyphen, or letters", "abc-123", false},
		{"valid contains letters", "abc123", false},
		{"invalid with slashes", "ab/cd", true},
		{"invalid with empty string", "", true},
		{"invalid with spaces", "ab cd", true},
		{"invalid path traversal", "../../etc", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTicket(tc.ticket)
			if tc.wantErr && err == nil {
				t.Errorf("validateTicket(%q) = nil, want error", tc.ticket)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("validateTicket(%q) = %v, want nil", tc.ticket, err)
			}
		})
	}
}

func TestEnsureTicketDir(t *testing.T) {
	// t.TempDir() creates a throwaway directory that is removed after the test.
	// Never use real paths (~/Desktop) in tests — tests must be self-contained.
	desktop := t.TempDir()

	// TODO: Call ensureTicketDir(desktop, "TEST-1") and check:
	//   1. err == nil
	//   2. The returned path ends with filepath.Join("tickets", "TEST-1")
	//   3. os.Stat on that path succeeds (directory was actually created)
	_ = desktop
	_ = filepath.Join
	_ = os.Stat
}

func TestEnsureTicketDirIdempotent(t *testing.T) {
	// TODO: Call ensureTicketDir twice with the same arguments.
	// The second call must not return an error (already-exists is not an error).
	desktop := t.TempDir()
	_ = desktop
}
