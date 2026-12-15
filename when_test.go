package validation

import (
	"fmt"
	"testing"
)

func TestWhen(t *testing.T) {
	fail := func(*int) error { return fmt.Errorf("nope") }
	if err := When(false, fail)(nil); err != nil {
		t.Fatalf("skipped rule ran: %v", err)
	}
	if err := When(true, fail)(nil); err == nil {
		t.Fatal("rule did not run")
	}
}
