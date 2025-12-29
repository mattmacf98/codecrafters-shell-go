package shell

import (
	"fmt"
	"testing"
)

func TestCommandNotFound(t *testing.T) {
	input := "not_a_command"
	shell := NewShell()
	output := shell.eval([]string{input})
	want := fmt.Sprintf("%s: command not found\n", input)
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}

func TestEcho(t *testing.T) {
	input := []string{"echo", "hello", "world"}
	shell := NewShell()
	output := shell.eval(input)
	want := "hello world\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}

func TestType(t *testing.T) {
	shell := NewShell()
	input := []string{"type", "echo"}
	output := shell.eval(input)
	want := "echo is a shell builtin\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}

	input = []string{"type", "not_a_command"}
	output = shell.eval(input)
	want = "not_a_command: not found\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}
