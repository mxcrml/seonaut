package services

// Astralrank: account creation policy.
//
// The SEONAUT_SIGNUP_ENABLED environment variable decides who can create an account:
//   - "true":  sign up is always open.
//   - "false": sign up is always closed.
//   - unset or any other value (default): sign up is open only while the
//     database has no account, so the instance belongs to its first user.

import (
	"log"
	"os"
	"strings"
)

// SignupEnvVar is the environment variable that controls the signup policy.
const SignupEnvVar = "SEONAUT_SIGNUP_ENABLED"

type (
	// UserCounter returns the number of accounts in the database.
	UserCounter interface {
		CountUsers() (int, error)
	}

	// SignupPolicy decides whether a new account can be created.
	SignupPolicy struct {
		counter UserCounter
		mode    string
	}
)

// NewSignupPolicy returns a policy for the given mode ("true", "false" or empty).
func NewSignupPolicy(counter UserCounter, mode string) *SignupPolicy {
	return &SignupPolicy{
		counter: counter,
		mode:    strings.ToLower(strings.TrimSpace(mode)),
	}
}

// Allowed reports whether a new account can be created right now.
// If the accounts can not be counted, sign up stays closed.
func (p *SignupPolicy) Allowed() bool {
	switch p.mode {
	case "true", "1", "yes", "open":
		return true
	case "false", "0", "no", "closed":
		return false
	}

	count, err := p.counter.CountUsers()
	if err != nil {
		log.Printf("signup policy: %v", err)
		return false
	}

	return count == 0
}

// GetSignupPolicy returns the signup policy configured with SEONAUT_SIGNUP_ENABLED.
func (c *Container) GetSignupPolicy() *SignupPolicy {
	return NewSignupPolicy(c.userRepository, os.Getenv(SignupEnvVar))
}
