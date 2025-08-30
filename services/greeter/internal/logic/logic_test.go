package logic

import "testing"

func TestGreet(t *testing.T) {
	if got := Greet("go"); got != "hello, go" {
		t.Fatalf("want %q, got %q", "hello, go", got)
	}
}
