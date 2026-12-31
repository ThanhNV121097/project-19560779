// Package limits holds the one rate limiter of each public write. A route that
// takes a write with no session wraps its handler in the limiter named for it;
// a route behind a session is never limited.
//
//	mux.Handle("POST /v1/auth/sign-up", limits.SignUp.Wrap(http.HandlerFunc(s.signUp)))
package limits

import (
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/ratelimit"
)

var (
	// SignUp allows 10 accounts an hour from one address.
	SignUp = ratelimit.New(10, time.Hour)
	// SignIn is its own allowance, so a busy sign-up does not lock people out.
	SignIn = ratelimit.New(20, time.Hour)
)
