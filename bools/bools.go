package bools

import (
	"fmt"

	"github.com/Devon-Henry/go-validation"
)

// BoolRule checks one bool pointer.
type BoolRule func(value *bool) error

type boolCheck struct {
	name  string
	ptr   *bool
	rules []BoolRule
}

// Field binds bool rules to a pointer. name is the field those errors belong to.
func Field(name string, ptr *bool, rules ...BoolRule) validation.Check {
	return boolCheck{name: name, ptr: ptr, rules: rules}
}

func (c boolCheck) Run() error {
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

// Required fails when the pointer is nil or the bool is false.
func Required(value *bool) error {
	if value == nil || !*value {
		return fmt.Errorf("is required")
	}
	return nil
}
