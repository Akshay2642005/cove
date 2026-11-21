package model

// User represents an authenticated HookRelay user, keyed by Clerk subject.
type User struct {
	Base
	ExternalAuthID string  `json:"-" db:"external_auth_id"`
	Email          *string `json:"email,omitempty" db:"email"`
}

// EnsureUserRequest is internal input for lazy user provisioning.
type EnsureUserRequest struct {
	ExternalAuthID string
	Email          *string
}
