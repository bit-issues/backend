package oauth_test

import (
	"testing"

	"github.com/bit-issues/backend/internal/oauth"
	"go.uber.org/zap"
)

func TestServiceEnabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  oauth.Config
		want bool
	}{
		{"empty config", oauth.Config{}, false},
		{"client id only", oauth.Config{ClientID: "key"}, false},
		{"client secret only", oauth.Config{ClientSecret: "secret"}, false},
		{"both credentials", oauth.Config{ClientID: "key", ClientSecret: "secret"}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc, err := oauth.NewService(tc.cfg, nil, nil, nil, zap.NewNop())
			if err != nil {
				t.Fatalf("NewService() error = %v", err)
			}
			if got := svc.Enabled(); got != tc.want {
				t.Fatalf("Enabled() = %v, want %v", got, tc.want)
			}
		})
	}
}
