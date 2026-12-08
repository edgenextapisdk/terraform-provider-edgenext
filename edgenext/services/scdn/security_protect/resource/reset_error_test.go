package resource

import (
	"errors"
	"strings"
	"testing"
)

func TestIsIgnorableResetError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{
			"database operation failed with 1011000",
			errors.New("API error: Database Operation Failed (code: 1011000)"),
			true,
		},
		{
			"wrapped 1011000",
			errors.New("failed to update WAF rule config: API error: Database Operation Failed (code: 1011000)"),
			true,
		},
		{
			"database operation failed without code",
			errors.New("api error: database operation failed"),
			true,
		},
		{
			"not found",
			errors.New("template not found"),
			true,
		},
		{
			"does not exist",
			errors.New("resource does not exist"),
			true,
		},
		{
			"404",
			errors.New("http status 404"),
			true,
		},
		{
			"permission error is not ignorable",
			errors.New("API error: Permission Denied (code: 1002001)"),
			false,
		},
		{
			"network error is not ignorable",
			errors.New("failed to perform request: connection refused"),
			false,
		},
		{
			"invalid parameter is not ignorable",
			errors.New("API error: Invalid parameters (code: 1000001)"),
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isIgnorableResetError(tt.err); got != tt.want {
				t.Errorf("isIgnorableResetError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsIgnorableResetErrorContainsWAFMessage(t *testing.T) {
	// Mirrors the exact error text produced by resourceScdnSecurityProtectionWafConfigDelete.
	err := errors.New("failed to reset WAF rule config: API error: Database Operation Failed (code: 1011000)")
	if !isIgnorableResetError(err) {
		t.Fatalf("expected WAF reset failure with 1011000 to be ignorable, got: %v", err)
	}
	if !strings.Contains(err.Error(), "1011000") {
		t.Fatal("test fixture should contain 1011000")
	}
}

func TestIsIgnorableResetErrorContainsDdosMessage(t *testing.T) {
	// Mirrors the exact error text produced by resourceScdnSecurityProtectionDdosConfigDelete.
	err := errors.New("failed to reset DDoS protection config: API error: Database Operation Failed (code: 1011000)")
	if !isIgnorableResetError(err) {
		t.Fatalf("expected DDoS reset failure with 1011000 to be ignorable, got: %v", err)
	}
}
