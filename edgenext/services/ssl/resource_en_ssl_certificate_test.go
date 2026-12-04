package ssl

import "testing"

func TestSuppressCertificateFormatDiff(t *testing.T) {
	const lf = "-----BEGIN CERTIFICATE-----\nQUJD\nREVG\n-----END CERTIFICATE-----\n"

	tests := []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{
			name: "identical content",
			old:  lf,
			new:  lf,
			want: true,
		},
		{
			name: "LF and CRLF",
			old:  lf,
			new:  "-----BEGIN CERTIFICATE-----\r\nQUJD\r\nREVG\r\n-----END CERTIFICATE-----\r\n",
			want: true,
		},
		{
			name: "real and escaped newlines",
			old:  lf,
			new:  "-----BEGIN CERTIFICATE-----\\r\\nQUJD\\r\\nREVG\\r\\n-----END CERTIFICATE-----\\r\\n",
			want: true,
		},
		{
			name: "spaces and tabs",
			old:  lf,
			new:  "-----BEGIN CERTIFICATE----- \tQUJD \tREVG\t -----END CERTIFICATE----- ",
			want: true,
		},
		{
			name: "different content",
			old:  lf,
			new:  "-----BEGIN CERTIFICATE-----\nQUJD\nREVH\n-----END CERTIFICATE-----\n",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := suppressCertificateFormatDiff("", tt.old, tt.new, nil); got != tt.want {
				t.Fatalf("suppressCertificateFormatDiff() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestResourceEdgenextSslCertificateImportableSensitiveFields(t *testing.T) {
	resource := ResourceEdgenextSslCertificate()

	for _, name := range []string{"certificate", "key"} {
		field, ok := resource.Schema[name]
		if !ok {
			t.Fatalf("expected schema field %q", name)
		}
		if field.Required {
			t.Errorf("%q must not be Required so import config generation can omit sensitive values", name)
		}
		if !field.Optional || !field.Computed {
			t.Errorf("%q must be Optional+Computed so values can be read during import", name)
		}
		if !field.Sensitive {
			t.Errorf("%q must remain Sensitive", name)
		}
	}
}
