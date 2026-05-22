package auth

import (
	"errors"
	"regexp"
)

var profileIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]{10}$`)

var ErrInvalidProfileID = errors.New("invalid_profile_id")

func ValidateProfileID(id string) error {
	if !profileIDPattern.MatchString(id) {
		return ErrInvalidProfileID
	}
	return nil
}
