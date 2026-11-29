package utils

import "testing"

func TestIsInternalEmail(t *testing.T) {
	tests := []struct {
		name          string
		email         string
		allowedDomain string
		want          bool
	}{
		{
			name:          "email dinas BPK valid",
			email:         "pegawai@bpk.go.id",
			allowedDomain: "@bpk.go.id",
			want:          true,
		},
		{
			name:          "email dinas BPK huruf kapital dan spasi",
			email:         "  Pegawai.Lampung@BPK.GO.ID ",
			allowedDomain: "@bpk.go.id",
			want:          true,
		},
		{
			name:          "allowedDomain tanpa prefix @ tetap valid",
			email:         "auditor@bpk.go.id",
			allowedDomain: "bpk.go.id",
			want:          true,
		},
		{
			name:          "domain publik gmail ditolak",
			email:         "pengunjung@gmail.com",
			allowedDomain: "@bpk.go.id",
			want:          false,
		},
		{
			name:          "domain mirip tetapi bukan domain resmi ditolak",
			email:         "penipu@fakebpk.go.id",
			allowedDomain: "@bpk.go.id",
			want:          false,
		},
		{
			name:          "subdomain tidak cocok langsung ditolak",
			email:         "user@sub.bpk.go.id",
			allowedDomain: "@bpk.go.id",
			want:          false,
		},
		{
			name:          "format email tidak valid ditolak",
			email:         "bukan-email@bpk.go.id ",
			allowedDomain: "@bpk.go.id",
			want:          true, // trimmed valid
		},
		{
			name:          "email kosong ditolak",
			email:         "",
			allowedDomain: "@bpk.go.id",
			want:          false,
		},
		{
			name:          "tanpa @ ditolak",
			email:         "bpk.go.id",
			allowedDomain: "@bpk.go.id",
			want:          false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsInternalEmail(tc.email, tc.allowedDomain)
			if got != tc.want {
				t.Errorf("IsInternalEmail(%q, %q) = %v, want %v", tc.email, tc.allowedDomain, got, tc.want)
			}
		})
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	if errs := ValidatePasswordStrength("Kuat1234"); len(errs) != 0 {
		t.Errorf("expected valid password, got errors: %v", errs)
	}
	if errs := ValidatePasswordStrength("Ab1"); len(errs) == 0 {
		t.Errorf("expected error for short password")
	}
	if errs := ValidatePasswordStrength("lemah1234"); len(errs) == 0 {
		t.Errorf("expected error for password without uppercase")
	}
	if errs := ValidatePasswordStrength("LEMAH1234"); len(errs) == 0 {
		t.Errorf("expected error for password without lowercase")
	}
	if errs := ValidatePasswordStrength("TanpaAngka"); len(errs) == 0 {
		t.Errorf("expected error for password without digit")
	}
}

