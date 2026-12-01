package services_test

import (
	"errors"
	"testing"

	"github.com/stjudewashere/seonaut/internal/services"
)

type fakeUserCounter struct {
	count int
	err   error
}

func (f fakeUserCounter) CountUsers() (int, error) {
	return f.count, f.err
}

func TestSignupPolicy(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		counter fakeUserCounter
		want    bool
	}{
		{"first account, empty database", "", fakeUserCounter{count: 0}, true},
		{"first account, one user", "", fakeUserCounter{count: 1}, false},
		{"first account, count error", "", fakeUserCounter{err: errors.New("db down")}, false},
		{"unknown value acts as default", "maybe", fakeUserCounter{count: 2}, false},
		{"forced open", "true", fakeUserCounter{count: 5}, true},
		{"forced open, any case", " TRUE ", fakeUserCounter{count: 5}, true},
		{"forced closed", "false", fakeUserCounter{count: 0}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := services.NewSignupPolicy(tt.counter, tt.mode)
			if got := p.Allowed(); got != tt.want {
				t.Errorf("Allowed() = %v, want %v", got, tt.want)
			}
		})
	}
}
