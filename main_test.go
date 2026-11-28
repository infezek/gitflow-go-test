package main

import (
	"strings"
	"testing"
)

func TestGreeting(t *testing.T) {
	cases := map[string]string{"": "Olá, mundo!", "   ": "Olá, mundo!", "Ana": "Olá, Ana!"}
	for in, want := range cases {
		if got := Greeting(in); got != want {
			t.Errorf("Greeting(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGreetingTruncatesLongNames(t *testing.T) {
	long := strings.Repeat("a", 80)
	want := "Olá, " + strings.Repeat("a", 50) + "!"
	if got := Greeting(long); got != want {
		t.Errorf("Greeting(long) = %q, want %q", got, want)
	}
}
