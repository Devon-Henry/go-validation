package ints

import (
	"fmt"

	"github.com/Devon-Henry/go-validation"
)

// IntRule checks one int pointer.
type IntRule func(value *int) error

type intCheck struct {
	name  string
	ptr   *int
	rules []IntRule
}

// Field binds int rules to a pointer. name is the field those errors belong to.
func Field(name string, ptr *int, rules ...IntRule) validation.Check {
	return intCheck{name: name, ptr: ptr, rules: rules}
}

func (c intCheck) Run() error {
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

// Required fails when the pointer is nil or the int is 0.
func Required(value *int) error {
	if value == nil || *value == 0 {
		return fmt.Errorf("is required")
	}
	return nil
}

func number(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

// Min fails when the int is less than n.
func Min(n int) IntRule {
	return func(value *int) error {
		if number(value) < n {
			return fmt.Errorf("must be at least %d", n)
		}
		return nil
	}
}

// Max fails when the int is greater than n.
func Max(n int) IntRule {
	return func(value *int) error {
		if number(value) > n {
			return fmt.Errorf("must be at most %d", n)
		}
		return nil
	}
}
