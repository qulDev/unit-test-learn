package helper

import (
	"testing"
)

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("Alice")
	expected := "Hello, Alice!"
	if result != expected {
		t.Errorf("HelloWorld(\"Alice\") = %q; want %q", result, expected)
	}
}

func TestHelloWorldError(t *testing.T) {
	result := HelloWorldError("Bob")
	expected := "Hello, Bub!"
	if result != expected {
		t.Errorf("HelloWorldError(\"Bob\") = %q; want %q", result, expected)
	}
}
