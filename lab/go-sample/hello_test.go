
package hello

import "testing"

func TestSay(t *testing.T) {
	if Say() != "hello" {
		t.Fatal("expected hello")
	}
}
