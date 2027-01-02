package jwt

import "time"

// WithinReuseGrace exposes withinReuseGrace to the external test package.
// This file is only compiled during testing, so it does not expand the
// production API.
func WithinReuseGrace(tok *Token, now time.Time, grace time.Duration) bool {
	return tok.withinReuseGrace(now, grace)
}
