package registry

import (
	"errors"
	"regexp"
)

var ErrInvalidName = errors.New("invalid package name")

var nameRe = regexp.MustCompile(`^(?:@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)

func ValidName(name string) bool {
	return nameRe.MatchString(name)
}
