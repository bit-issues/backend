package jwt

import (
	"fmt"
	"time"
)

const (
	minSecretLength = 32
)

type Config struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Issuer     string
	// ReuseGrace is the window during which an already-rotated refresh
	// token may be presented again (e.g. by a second browser tab refreshing
	// concurrently). It never applies to logout/password revocations, and
	// grace reuse mints a sibling token instead of revoking the successor.
	ReuseGrace time.Duration
}

func (c Config) Validate() error {
	if c.Secret == "" {
		return fmt.Errorf("%w: secret is required", ErrInvalidConfig)
	}

	if len(c.Secret) < minSecretLength {
		return fmt.Errorf("%w: secret must be at least %d bytes", ErrInvalidConfig, minSecretLength)
	}

	if c.AccessTTL <= 0 {
		return fmt.Errorf("%w: access ttl must be positive", ErrInvalidConfig)
	}

	if c.RefreshTTL <= 0 {
		return fmt.Errorf("%w: refresh ttl must be positive", ErrInvalidConfig)
	}

	if c.ReuseGrace < 0 {
		return fmt.Errorf("%w: reuse grace must not be negative", ErrInvalidConfig)
	}

	return nil
}
