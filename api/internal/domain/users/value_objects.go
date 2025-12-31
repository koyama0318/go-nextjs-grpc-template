package users

import (
	"errors"
	"regexp"
)

var (
	ErrInvalidCognitoSub = errors.New("invalid cognito_sub format")
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrInvalidName       = errors.New("name must be between 1 and 100 characters")
)

// CognitoSub represents AWS Cognito user identifier
type CognitoSub struct {
	value string
}

func NewCognitoSub(value string) (CognitoSub, error) {
	if value == "" {
		return CognitoSub{}, ErrInvalidCognitoSub
	}
	// Basic validation: non-empty string
	// AWS Cognito sub format: region:uuid (e.g., us-east-1:12345678-...)
	if len(value) < 10 {
		return CognitoSub{}, ErrInvalidCognitoSub
	}
	return CognitoSub{value: value}, nil
}

func (c CognitoSub) String() string {
	return c.value
}

// Email represents user email address
type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	if value == "" {
		return Email{}, ErrInvalidEmail
	}
	// Basic email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(value) {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: value}, nil
}

func (e Email) String() string {
	return e.value
}

// Name represents user display name
type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	if len(value) < 1 || len(value) > 100 {
		return Name{}, ErrInvalidName
	}
	return Name{value: value}, nil
}

func (n Name) String() string {
	return n.value
}
