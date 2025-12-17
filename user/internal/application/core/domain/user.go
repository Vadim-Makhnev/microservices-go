package domain

import (
	"errors"
	"regexp"
	"time"
)

var (
	ErrNotFound          = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

type Validator struct {
	Errors map[string]string
}

func NewValidator() *Validator {
	return &Validator{
		Errors: make(map[string]string),
	}
}

type User struct {
	ID        int64
	Name      string
	Email     string
	Password  string
	Version   int64
	CreatedAt time.Time
}

func (v *Validator) AddError(key, message string) {
	if _, exists := v.Errors[key]; !exists {
		v.Errors[key] = message
	}
}

func (v *Validator) Check(ok bool, key, message string) {
	if !ok {
		v.AddError(key, message)
	}
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}
