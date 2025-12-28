package main

import (
	"fmt"
	"testing"
)

func TestCommandNotFound(t *testing.T) {
	input := "not_a_command"
	cmd, _ := eval(input)
	if cmd != CommandNotFound {
		t.Errorf("expected CommandNotFound, got %v", cmd)
	}
	want := fmt.Sprintf("%s: command not found", input)
	got := respond(cmd, input)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestEcho(t *testing.T) {
	input := "echo hello world"
	cmd, parsedInput := eval(input)
	if cmd != Echo {
		t.Errorf("expected Echo, got %v", cmd)
	}
	want := "hello world"
	got := respond(cmd, parsedInput)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestType(t *testing.T) {
	input := "type echo"
	cmd, parsedInput := eval(input)
	if cmd != Type {
		t.Errorf("expected Type, got %v", cmd)
	}
	want := "echo is a shell builtin"
	got := respond(cmd, parsedInput)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}

	input = "type not_a_command"
	cmd, parsedInput = eval(input)
	if cmd != ExecutableNotFound {
		t.Errorf("expected ExecutableNotFound, got %v", cmd)
	}
	want = "not_a_command: not found"
	got = respond(cmd, parsedInput)
	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}
