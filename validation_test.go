package validation_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Devon-Henry/go-validation"
	"github.com/Devon-Henry/go-validation/vstrings"
)

type helloBody struct {
	Input string `json:"input"`
}

func (h *helloBody) Rules(context.Context) validation.Rules {
	return validation.For(h,
		vstrings.Field("input", &h.Input, vstrings.Required, vstrings.MaxLength(255)),
	)
}

func TestValidateRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader(`{"input":"world"}`))
	body, err := validation.Validate[helloBody](req)
	if err != nil {
		t.Fatalf("valid body: %v", err)
	}
	if body.Input != "world" {
		t.Fatalf("input %q", body.Input)
	}

	req = httptest.NewRequest(http.MethodPost, "/body", strings.NewReader(`{}`))
	_, err = validation.Validate[helloBody](req)
	var errs validation.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Field != "input" || errs[0].Message != "is required" {
		t.Fatalf("empty: %v", err)
	}

	req = httptest.NewRequest(http.MethodPost, "/body", strings.NewReader(`{"input":"`+strings.Repeat("x", 256)+`"}`))
	_, err = validation.Validate[helloBody](req)
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Message != "must be at most 255 characters" {
		t.Fatalf("max: %v", err)
	}
}

func TestQueryAndPath(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/orgs/someid?input=12", nil)
	req.SetPathValue("orgID", "someid")

	got, err := validation.Query(req, "input", vstrings.Required, vstrings.IsInt)
	if err != nil || got != "12" {
		t.Fatalf("query: %q %v", got, err)
	}

	got, err = validation.Path(req, "orgID", vstrings.Required, vstrings.MaxLength(10))
	if err != nil || got != "someid" {
		t.Fatalf("path: %q %v", got, err)
	}

	req = httptest.NewRequest(http.MethodGet, "/query?input=nope", nil)
	_, err = validation.Query(req, "input", vstrings.IsInt)
	var errs validation.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Field != "input" || errs[0].Message != "must be an string that converts to an integer" {
		t.Fatalf("query int: %v", err)
	}
}
