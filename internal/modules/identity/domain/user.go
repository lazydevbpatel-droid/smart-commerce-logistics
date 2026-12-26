package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusLocked   UserStatus = "locked"
)

type User struct {
	ID              uuid.UUID
	Email           string
	EmailNormalized string
	PasswordHash    string
	FirstName       string
	LastName        string
	Status          UserStatus
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewUser(
	email string,
	passwordHash string,
	firstName string,
	lastName string,
) (*User, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))

	if normalizedEmail == "" {
		return nil, ErrInvalidEmail
	}

	if passwordHash == "" {
		return nil, ErrInvalidPassword
	}

	return &User{
		Email:           strings.TrimSpace(email),
		EmailNormalized: normalizedEmail,
		PasswordHash:    passwordHash,
		FirstName:       strings.TrimSpace(firstName),
		LastName:        strings.TrimSpace(lastName),
		Status:          UserStatusActive,
	}, nil
}

func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

func (u *User) SetStatus(status UserStatus) error {
	switch status {
	case UserStatusActive, UserStatusInactive, UserStatusLocked:
		u.Status = status
		return nil
	default:
		return ErrInvalidUserStatus
	}
}
