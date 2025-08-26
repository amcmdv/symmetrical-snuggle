
package hello

import "testing"

// Negative test: ensure Say() does NOT return an empty string.
func TestSayNotEmpty(t *testing.T) {
	got := Say ()
	if got == "" {
		t.Fatal("Say() returned empty string, expected non-empty")
	}
}

// Negative test: ensure Say() does NOT return a wrong string.
func TestSayNotGoodbye(t *testing.T) {
	got := Say ()
	if got == "goodbye" {
		t.Fatal("Say() returned 'goodbye', expected something else")
	}
}