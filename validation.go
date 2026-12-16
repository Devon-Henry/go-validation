package validation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Check is one field's rules. String, int, and bool checks all implement it.
type Check interface {
	Run() error
}

// Rules is the set of checks for a value.
type Rules struct {
	checks []Check
}

// FieldError is one failed rule.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Errors is every failed rule from a Validate call.
type Errors []FieldError

func (e Errors) Error() string {
	msgs := make([]string, len(e))
	for i, fe := range e {
		if fe.Field == "" {
			msgs[i] = fe.Message
			continue
		}
		msgs[i] = fe.Field + ": " + fe.Message
	}
	return strings.Join(msgs, "\n")
}

// For collects checks for a value.
func For[T any](_ *T, checks ...Check) Rules {
	return Rules{checks: checks}
}

// When runs rule only when cond is true. cond is read when Rules is built.
func When[T any](cond bool, rule func(*T) error) func(*T) error {
	if !cond {
		return func(*T) error { return nil }
	}
	return rule
}

// Validate runs the checks and returns nil, or an Errors value.
func (r Rules) Validate() error {
	var errs Errors
	for _, check := range r.checks {
		err := check.Run()
		if err == nil {
			continue
		}
		var more Errors
		if errors.As(err, &more) {
			errs = append(errs, more...)
			continue
		}
		errs = append(errs, FieldError{Message: err.Error()})
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// Validate unmarshals the JSON body of r into T and runs T's Rules method.
func Validate[T any](r *http.Request) (T, error) {
	var body T
	buf, err := io.ReadAll(r.Body)
	if err != nil {
		return body, err
	}
	if err = json.Unmarshal(buf, &body); err != nil {
		var unmarshalErr *json.UnmarshalTypeError
		if errors.As(err, &unmarshalErr) {
			return body, fmt.Errorf(
				"Invalid type for field '%s': expected %s, got %s",
				unmarshalErr.Field,
				unmarshalErr.Type,
				unmarshalErr.Value,
			)
		}
		return body, err
	}
	ruled, ok := any(&body).(interface{ Rules(ctx context.Context) Rules })
	if !ok {
		return body, fmt.Errorf("%T has no Rules method", body)
	}
	err = ruled.Rules(r.Context()).Validate()
	return body, err
}

// Query reads one query parameter and runs the string rules against it.
func Query(r *http.Request, queryParam string, rules ...func(*string) error) (string, error) {
	value := r.URL.Query().Get(queryParam)
	return value, checkString(queryParam, &value, rules).Validate()
}

// Path reads one path parameter and runs the string rules against it.
func Path(r *http.Request, pathParam string, rules ...func(*string) error) (string, error) {
	value := r.PathValue(pathParam)
	return value, checkString(pathParam, &value, rules).Validate()
}

type paramCheck struct {
	name  string
	value *string
	rules []func(*string) error
}

func (p paramCheck) Run() error {
	var errs Errors
	for _, rule := range p.rules {
		if err := rule(p.value); err != nil {
			errs = append(errs, FieldError{Field: p.name, Message: err.Error()})
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

func checkString(name string, value *string, rules []func(*string) error) Rules {
	return Rules{checks: []Check{paramCheck{name: name, value: value, rules: rules}}}
}
