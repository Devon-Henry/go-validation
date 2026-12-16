package vstrings

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"uuid"

	"slices"

	"github.com/Devon-Henry/go-validation"
)

// StringRule checks one string pointer.
type StringRule func(value *string) error

type stringCheck struct {
	name  string
	ptr   *string
	rules []StringRule
}

// Field binds string rules to a pointer. name is the field those errors belong to.
func Field(name string, ptr *string, rules ...StringRule) validation.Check {
	return stringCheck{name: name, ptr: ptr, rules: rules}
}

func (c stringCheck) Run() error {
	var errs validation.Errors
	for _, rule := range c.rules {
		if err := rule(c.ptr); err != nil {
			errs = append(errs, validation.FieldError{Field: c.name, Message: err.Error()})
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// Required fails when the pointer is nil or the string is empty.
func Required(value *string) error {
	if value == nil || *value == "" {
		return fmt.Errorf("is required")
	}
	return nil
}

func characters(n int) string {
	if n == 1 {
		return "1 character"
	}
	return fmt.Sprintf("%d characters", n)
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// MinLength fails when the string is shorter than n characters.
func MinLength(n int) StringRule {
	return func(value *string) error {
		if utf8.RuneCountInString(text(value)) < n {
			return fmt.Errorf("must be at least %s", characters(n))
		}
		return nil
	}
}

// MaxLength fails when the string is longer than n characters.
func MaxLength(n int) StringRule {
	return func(value *string) error {
		if utf8.RuneCountInString(text(value)) > n {
			return fmt.Errorf("must be at most %s", characters(n))
		}
		return nil
	}
}

// IsInt fails when the string is not an integer. The field stays a string.
func IsInt(value *string) error {
	if _, err := strconv.Atoi(text(value)); err != nil {
		return fmt.Errorf("must be an string that converts to an integer")
	}
	return nil
}

// IsFloat fails when the string is not a number. The field stays a string.
func IsFloat(value *string) error {
	if _, err := strconv.ParseFloat(text(value), 64); err != nil {
		return fmt.Errorf("must be a string that converts to a number")
	}
	return nil
}

// IsUID fails when the string is not a UUID. The parsed value is discarded.
func IsUUID(value *string) error {
	if _, err := uuid.Parse(text(value)); err != nil {
		return fmt.Errorf("must be a valid uuid")
	}
	return nil
}

// Contains fails when the string is not in allowed.
func Contains(allowed []string) StringRule {
	return func(value *string) error {
		if slices.Contains(allowed, text(value)) {
			return nil
		}
		return fmt.Errorf("must be one of %s", strings.Join(allowed, ", "))
	}
}

func IsEmail(value *string) error {
	if !regexp.MustCompile(`^[a-zA-Z0-9_.+-]+@[a-zA-Z0-9-]+\.[a-zA-Z0-9.-]+$`).MatchString(*value) {
		return fmt.Errorf("must be a valid email address")
	}
	return nil
}
