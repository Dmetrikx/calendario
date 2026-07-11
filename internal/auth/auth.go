// Package auth implements single-user login: verifying the configured
// username/password against the request and issuing/validating opaque,
// server-side session tokens.
package auth

import "time"

const sessionTTL = 30 * 24 * time.Hour
