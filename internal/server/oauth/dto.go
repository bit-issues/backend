package oauth

import (
	"strings"
	"time"

	"github.com/bit-issues/backend/internal/oauth"
	clientgo "github.com/bit-issues/client-go"
)

// NewStatusResponse maps the OAuth client configuration and a stored token to
// the status DTO.
func NewStatusResponse(configured bool, token *oauth.Token) clientgo.StatusResponse {
	response := clientgo.StatusResponse{
		Configured:  configured,
		Connected:   false,
		ConnectedAt: nil,
		ExpiresAt:   nil,
		Scopes:      nil,
	}
	if !configured || token == nil {
		return response
	}

	response.Connected = true
	if !token.CreatedAt.IsZero() {
		connectedAt := token.CreatedAt.Format(time.RFC3339)
		response.ConnectedAt = &connectedAt
	}
	if !token.ExpiresAt.IsZero() {
		expiresAt := token.ExpiresAt.Format(time.RFC3339)
		response.ExpiresAt = &expiresAt
	}
	if scopes := strings.Fields(token.Scopes); len(scopes) > 0 {
		response.Scopes = scopes
	}

	return response
}
