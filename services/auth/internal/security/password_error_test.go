package security

import (
	"errors"
	"strings"
	"testing"
)

func TestVerifyPassword_InvalidEncodedHashes(t *testing.T) {
	tests := []struct {
		name string
		hash string
		want string
	}{
		{
			name: "invalid format",
			hash: "not-a-hash",
			want: "invalid password hash format",
		},
		{
			name: "invalid algorithm",
			hash: "$bcrypt$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA",
			want: "invalid password hash format",
		},
		{
			name: "wrong parameter count",
			hash: "$argon2id$v=19$m=65536,t=3$c2FsdA$aGFzaA",
			want: "invalid password hash parameters",
		},
		{
			name: "wrong memory parameter name",
			hash: "$argon2id$v=19$x=65536,t=3,p=2$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "invalid memory parameter value",
			hash: "$argon2id$v=19$m=invalid,t=3,p=2$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "wrong time parameter name",
			hash: "$argon2id$v=19$m=65536,x=3,p=2$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "invalid time parameter value",
			hash: "$argon2id$v=19$m=65536,t=invalid,p=2$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "wrong threads parameter name",
			hash: "$argon2id$v=19$m=65536,t=3,x=2$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "invalid threads parameter value",
			hash: "$argon2id$v=19$m=65536,t=3,p=invalid$c2FsdA$aGFzaA",
			want: "invalid argon2 parameter",
		},
		{
			name: "invalid salt encoding",
			hash: "$argon2id$v=19$m=65536,t=3,p=2$!$aGFzaA",
			want: "decode password salt",
		},
		{
			name: "invalid hash encoding",
			hash: "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$!",
			want: "decode password hash",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := VerifyPassword("password", tt.hash)

			if err == nil {
				t.Fatal("expected error")
			}

			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf(
					"expected error containing %q, got %v",
					tt.want,
					err,
				)
			}
		})
	}
}

func TestParseArgonParameter(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		param   string
		want    uint64
		wantErr bool
	}{
		{
			name:  "valid",
			value: "m=65536",
			param: "m",
			want:  65536,
		},
		{
			name:    "missing equals",
			value:   "m65536",
			param:   "m",
			wantErr: true,
		},
		{
			name:    "wrong parameter",
			value:   "t=3",
			param:   "m",
			wantErr: true,
		},
		{
			name:    "invalid number",
			value:   "m=abc",
			param:   "m",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgonParameter(tt.value, tt.param)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestHashPassword_RandomSourceFailure(t *testing.T) {
	original := readPasswordSalt
	readPasswordSalt = func([]byte) (int, error) {
		return 0, errors.New("random source unavailable")
	}
	t.Cleanup(func() {
		readPasswordSalt = original
	})

	hash, err := HashPassword("test-password")
	if err == nil {
		t.Fatal("expected salt generation error")
	}
	if hash != "" {
		t.Fatalf("expected empty hash, got %q", hash)
	}
	if !strings.Contains(err.Error(), "generate password salt") {
		t.Fatalf("unexpected error: %v", err)
	}
}
