package oauth_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/bit-issues/backend/internal/oauth"
	serveroauth "github.com/bit-issues/backend/internal/server/oauth"
	clientgo "github.com/bit-issues/client-go"
)

func TestNewStatusResponse(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.August, 24, 12, 0, 0, 0, time.UTC)
	expiresAt := createdAt.Add(2 * time.Hour)
	connectedAt := "2026-08-24T12:00:00Z"
	expiresAtValue := "2026-08-24T14:00:00Z"

	token := &oauth.Token{
		Scopes:    "webhook pullrequest",
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}

	tests := []struct {
		name       string
		configured bool
		token      *oauth.Token
		want       clientgo.StatusResponse
	}{
		{
			name:       "client not configured",
			configured: false,
			token:      token,
			want:       clientgo.StatusResponse{Configured: false},
		},
		{
			name:       "configured without token",
			configured: true,
			token:      nil,
			want:       clientgo.StatusResponse{Configured: true},
		},
		{
			name:       "configured with token without timestamps",
			configured: true,
			token:      &oauth.Token{},
			want: clientgo.StatusResponse{
				Configured: true,
				Connected:  true,
			},
		},
		{
			name:       "configured and connected",
			configured: true,
			token:      token,
			want: clientgo.StatusResponse{
				Configured:  true,
				Connected:   true,
				ConnectedAt: &connectedAt,
				ExpiresAt:   &expiresAtValue,
				Scopes:      []string{"webhook", "pullrequest"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := serveroauth.NewStatusResponse(tc.configured, tc.token)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("status response = %+v, want %+v", got, tc.want)
			}
		})
	}
}
