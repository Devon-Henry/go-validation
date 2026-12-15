package vstrings

import (
	"errors"
	"testing"

	"uuid"

	"github.com/Devon-Henry/go-validation"
)

func TestStringRules(t *testing.T) {
	input := "Ada"
	role := "admin"
	if err := Field("input", &input, Required, MinLength(2), MaxLength(5)).Run(); err != nil {
		t.Fatalf("input: %v", err)
	}
	if err := Field("role", &role, Contains([]string{"admin", "member"})).Run(); err != nil {
		t.Fatalf("role: %v", err)
	}

	input = ""
	role = "guest"
	err := Field("input", &input, Required, MinLength(2)).Run()
	var errs validation.Errors
	if !errors.As(err, &errs) || len(errs) != 2 || errs[0].Field != "input" || errs[0].Message != "is required" || errs[1].Message != "must be at least 2 characters" {
		t.Fatalf("empty input: %v", err)
	}
	err = Field("role", &role, Contains([]string{"admin", "member"})).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be one of admin, member" {
		t.Fatalf("contains: %v", err)
	}

	var missing *string
	err = Field("input", missing, Required).Run()
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Message != "is required" {
		t.Fatalf("nil: %v", err)
	}

	n := "12"
	if err := Field("input", &n, IsInt, IsFloat).Run(); err != nil {
		t.Fatalf("number: %v", err)
	}
	n = "1.5"
	err = Field("input", &n, IsFloat).Run()
	if err != nil {
		t.Fatalf("float: %v", err)
	}
	n = "nope"
	err = Field("input", &n, IsFloat).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be a string that converts to a number" {
		t.Fatalf("bad float: %v", err)
	}
	err = Field("input", &n, IsInt).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be an string that converts to an integer" {
		t.Fatalf("to int: %v", err)
	}

	id := uuid.NewV7().String()
	if err := Field("id", &id, IsUUID).Run(); err != nil {
		t.Fatalf("uid: %v", err)
	}
	id = "not-a-uuid"
	err = Field("id", &id, IsUUID).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be a valid uuid" {
		t.Fatalf("bad uid: %v", err)
	}

	input = "too-long"
	err = Field("input", &input, MaxLength(5)).Run()
	if !errors.As(err, &errs) || errs[0].Message != "must be at most 5 characters" {
		t.Fatalf("max: %v", err)
	}
}
