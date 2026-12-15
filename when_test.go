package validation

import (
	"fmt"
	"testing"
)

func BenchmarkWhen(b *testing.B) {
	rule := When(true, func(*int) error { return nil })
	for b.Loop() {
		if err := rule(nil); err != nil {
			b.Fatal(err)
		}
	}
}

func TestWhen(t *testing.T) {
	fail := func(*int) error { return fmt.Errorf("nope") }
	if err := When(false, fail)(nil); err != nil {
		t.Fatalf("skipped rule ran: %v", err)
	}
	if err := When(true, fail)(nil); err == nil {
		t.Fatal("rule did not run")
	}
}
