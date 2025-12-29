package shell

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/app/token"
)

func TestCommandNotFound(t *testing.T) {
	tokenParser := token.NewTokenParser("not_a_command")
	input := tokenParser.GetTokens()
	shell := NewShell()
	output := shell.eval(input)
	want := "not_a_command: command not found\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}

func TestEcho(t *testing.T) {
	tokenParser := token.NewTokenParser("echo hello world")
	input := tokenParser.GetTokens()
	shell := NewShell()
	output := shell.eval(input)
	want := "hello world\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}

func TestType(t *testing.T) {
	shell := NewShell()
	tokenParser := token.NewTokenParser("type echo")
	input := tokenParser.GetTokens()
	output := shell.eval(input)
	want := "echo is a shell builtin\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}

	tokenParser = token.NewTokenParser("type not_a_command")
	input = tokenParser.GetTokens()
	output = shell.eval(input)
	want = "not_a_command: not found\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}

func TestQuoted(t *testing.T) {
	tokenParser := token.NewTokenParser("echo 'hello     world'")
	input := tokenParser.GetTokens()
	shell := NewShell()
	output := shell.eval(input)
	want := "hello     world\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}

	tokenParser = token.NewTokenParser("echo hello     world")
	input = tokenParser.GetTokens()
	output = shell.eval(input)
	want = "hello world\n"
	if output != want {
		t.Errorf("expected %s, got %s", want, output)
	}
}
