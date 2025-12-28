package shell

import (
	"fmt"
	"testing"
)

func TestCommandNotFound(t *testing.T) {
	input := "not_a_command"
	shell := NewShell()
	cmd := shell.eval(input)
	if cmd.Type != CommandNotFound {
		t.Errorf("expected CommandNotFound, got %v", cmd)
	}
	want := fmt.Sprintf("%s: command not found\n", input)
	got := shell.respond(cmd)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestEcho(t *testing.T) {
	input := "echo hello world"
	shell := NewShell()
	cmd := shell.eval(input)
	if cmd.Type != Echo {
		t.Errorf("expected Echo, got %v", cmd)
	}
	want := "hello world\n"
	got := shell.respond(cmd)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestType(t *testing.T) {
	shell := NewShell()
	input := "type echo"
	cmd := shell.eval(input)
	if cmd.Type != BuiltinType {
		t.Errorf("expected Type, got %v", cmd)
	}
	want := "echo is a shell builtin\n"
	got := shell.respond(cmd)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}

	input = "type not_a_command"
	cmd = shell.eval(input)
	if cmd.Type != ExecutableNotFound {
		t.Errorf("expected ExecutableNotFound, got %v", cmd)
	}
	want = "not_a_command: not found\n"
	got = shell.respond(cmd)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}
