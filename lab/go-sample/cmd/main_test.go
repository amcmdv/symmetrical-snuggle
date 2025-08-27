package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestMainPrintsHello(t *testing.T) {
	//capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	main() // runs fmt.PrintLn(hello.say())

	// stop capture and read
	_ = w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	got := strings.TrimSpace(string(out))

	want := "hello"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
