package users_test

import (
	"testing"

	"github.com/bit-issues/backend/internal/users"
)

func TestIsValidRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role users.Role
		want bool
	}{
		{name: "admin", role: users.RoleAdmin, want: true},
		{name: "user", role: users.RoleUser, want: true},
		{name: "support", role: users.RoleSupport, want: true},
		{name: "empty", role: users.Role(""), want: false},
		{name: "unknown", role: users.Role("moderator"), want: false},
		{name: "uppercase admin", role: users.Role("ADMIN"), want: false},
		{name: "uppercase support", role: users.Role("SUPPORT"), want: false},
		{name: "leading space", role: users.Role(" support"), want: false},
		{name: "trailing space", role: users.Role("support "), want: false},
		{name: "prefix lookalike", role: users.Role("superuser"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := users.IsValidRole(tt.role); got != tt.want {
				t.Fatalf("IsValidRole(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestRoleConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		role users.Role
		want string
	}{
		{role: users.RoleAdmin, want: "admin"},
		{role: users.RoleUser, want: "user"},
		{role: users.RoleSupport, want: "support"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if string(tt.role) != tt.want {
				t.Fatalf("role constant = %q, want %q", tt.role, tt.want)
			}
			if !users.IsValidRole(tt.role) {
				t.Fatalf("IsValidRole(%q) = false, want true", tt.role)
			}
		})
	}
}
