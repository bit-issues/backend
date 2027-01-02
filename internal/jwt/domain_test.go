package jwt_test

import (
	"testing"
	"time"

	"github.com/bit-issues/backend/internal/jwt"
)

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}

func TestTokenWithinReuseGrace(t *testing.T) {
	t.Parallel()

	now := mustTime(t, "2027-01-02T12:00:30Z")

	tests := []struct {
		name  string
		token *jwt.Token
		grace time.Duration
		want  bool
	}{
		{
			name:  "nil token",
			token: nil,
			grace: 30 * time.Second,
			want:  false,
		},
		{
			name:  "live token not revoked",
			token: &jwt.Token{Revoked: false},
			grace: 30 * time.Second,
			want:  false,
		},
		{
			name: "rotation revoked inside grace",
			token: &jwt.Token{
				Revoked:        true,
				ReplacedByHash: "successor-hash",
				RevokedAt:      new(mustTime(t, "2027-01-02T12:00:10Z")),
			},
			grace: 30 * time.Second,
			want:  true,
		},
		{
			name: "rotation revoked exactly at grace boundary",
			token: &jwt.Token{
				Revoked:        true,
				ReplacedByHash: "successor-hash",
				RevokedAt:      new(mustTime(t, "2027-01-02T12:00:00Z")),
			},
			grace: 30 * time.Second,
			want:  true,
		},
		{
			name: "rotation revoked past grace",
			token: &jwt.Token{
				Revoked:        true,
				ReplacedByHash: "successor-hash",
				RevokedAt:      new(mustTime(t, "2027-01-02T11:59:59Z")),
			},
			grace: 30 * time.Second,
			want:  false,
		},
		{
			name: "hard revocation without successor",
			token: &jwt.Token{
				Revoked:   true,
				RevokedAt: new(mustTime(t, "2027-01-02T12:00:10Z")),
			},
			grace: 30 * time.Second,
			want:  false,
		},
		{
			name: "rotation revocation without timestamp",
			token: &jwt.Token{
				Revoked:        true,
				ReplacedByHash: "successor-hash",
			},
			grace: 30 * time.Second,
			want:  false,
		},
		{
			name: "grace disabled",
			token: &jwt.Token{
				Revoked:        true,
				ReplacedByHash: "successor-hash",
				RevokedAt:      new(mustTime(t, "2027-01-02T12:00:29Z")),
			},
			grace: 0,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := jwt.WithinReuseGrace(tt.token, now, tt.grace); got != tt.want {
				t.Fatalf("WithinReuseGrace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	valid := jwt.Config{
		Secret:     "01234567890123456789012345678901",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
		Issuer:     "bitissues.dev",
		ReuseGrace: 30 * time.Second,
	}

	tests := []struct {
		name   string
		mutate func(*jwt.Config)
		wantOK bool
	}{
		{
			name:   "zero grace allowed",
			mutate: func(c *jwt.Config) { c.ReuseGrace = 0 },
			wantOK: true,
		},
		{
			name:   "positive grace allowed",
			mutate: func(c *jwt.Config) { c.ReuseGrace = 30 * time.Second },
			wantOK: true,
		},
		{
			name:   "negative grace rejected",
			mutate: func(c *jwt.Config) { c.ReuseGrace = -time.Second },
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := valid
			tt.mutate(&cfg)
			err := cfg.Validate()
			if tt.wantOK && err != nil {
				t.Fatalf("Validate() error = %v, want nil", err)
			}
			if !tt.wantOK && err == nil {
				t.Fatalf("Validate() error = nil, want error")
			}
		})
	}
}
