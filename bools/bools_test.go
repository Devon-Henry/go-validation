package bools

import (
	"errors"
	"testing"

	"github.com/Devon-Henry/go-validation"
)

func TestBoolRequired(t *testing.T) {
	ok := true
	if err := Field("accepted", &ok, Required).Run(); err != nil {
		t.Fatalf("true: %v", err)
	}

	no := false
	err := Field("accepted", &no, Required).Run()
	var errs validation.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Field != "accepted" || errs[0].Message != "is required" {
		t.Fatalf("false: %+v", errs)
	}

	var missing *bool
	err = Field("accepted", missing, Required).Run()
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Field != "accepted" || errs[0].Message != "is required" {
		t.Fatalf("nil: %v", err)
	}
}
