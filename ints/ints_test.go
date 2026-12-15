package ints

import (
	"errors"
	"testing"

	"github.com/Devon-Henry/go-validation"
)

func TestIntRules(t *testing.T) {
	age := 36
	if err := Field("age", &age, Required, Min(1), Max(120)).Run(); err != nil {
		t.Fatalf("age: %v", err)
	}

	age = 0
	err := Field("age", &age, Required, Min(1)).Run()
	var errs validation.Errors
	if !errors.As(err, &errs) || len(errs) != 2 || errs[0].Field != "age" || errs[0].Message != "is required" || errs[1].Message != "must be at least 1" {
		t.Fatalf("zero: %+v", errs)
	}

	var missing *int
	err = Field("age", missing, Required).Run()
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Field != "age" || errs[0].Message != "is required" {
		t.Fatalf("nil: %v", err)
	}

	age = 121
	err = Field("age", &age, Max(120)).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be at most 120" {
		t.Fatalf("max: %v", err)
	}
}
