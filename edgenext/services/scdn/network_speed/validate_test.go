package networkspeed

import (
	"strings"
	"testing"
)

func TestValidateNetworkSpeedBusinessFields(t *testing.T) {
	tests := []struct {
		name      string
		idKnown   bool
		id        int
		idOK      bool
		typeKnown bool
		bizType   string
		typeOK    bool
		wantErr   string
	}{
		{
			name:    "both known and valid",
			idKnown: true, id: 4528, idOK: true,
			typeKnown: true, bizType: "tpl", typeOK: true,
		},
		{
			name:    "business_id known after apply skips validation",
			idKnown: false, id: 0, idOK: false,
			typeKnown: true, bizType: "tpl", typeOK: true,
		},
		{
			name:    "both known after apply skips validation",
			idKnown: false, id: 0, idOK: false,
			typeKnown: false, bizType: "", typeOK: false,
		},
		{
			name:    "business_type known after apply skips type validation",
			idKnown: true, id: 4528, idOK: true,
			typeKnown: false, bizType: "", typeOK: false,
		},
		{
			name:    "known zero business_id is rejected",
			idKnown: true, id: 0, idOK: false,
			typeKnown: true, bizType: "tpl", typeOK: true,
			wantErr: "business_id is required for new resources",
		},
		{
			name:    "known but unset business_id is rejected",
			idKnown: true, id: 100, idOK: false,
			typeKnown: true, bizType: "tpl", typeOK: true,
			wantErr: "business_id is required for new resources",
		},
		{
			name:    "known empty business_type is rejected",
			idKnown: true, id: 4528, idOK: true,
			typeKnown: true, bizType: "", typeOK: false,
			wantErr: "business_type is required for new resources",
		},
		{
			name:    "valid id with unknown type is deferred",
			idKnown: true, id: 4528, idOK: true,
			typeKnown: false, bizType: "", typeOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateNetworkSpeedBusinessFields(
				tt.idKnown, tt.id, tt.idOK,
				tt.typeKnown, tt.bizType, tt.typeOK,
			)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestValidateNetworkSpeedBusinessFieldsUnknownIDAcceptsAnyType(t *testing.T) {
	// When business_id comes from rule_template.id, it is unknown at plan time.
	// Even a fully known business_type must not trigger a business_id error.
	err := validateNetworkSpeedBusinessFields(false, 0, false, true, "tpl", true)
	if err != nil {
		t.Fatalf("expected unknown business_id to defer validation, got: %v", err)
	}
}
