package command

import (
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type ShellCommand interface {
	Execute(inputReader *shellIo.InputReader) error
	GetType() string
	SetStdin(io.Reader)
	SetStdout(io.Writer)
	SetStderr(io.Writer)
	SetStdoutRedirected(bool)
	SetStderrRedirected(bool)
	GetStdoutRedirected() bool
	GetStderrRedirected() bool
}

func CreateCommand(args []string, inputReader *shellIo.InputReader) ShellCommand {
	if len(args) == 0 {
		return nil
	}

	switch args[0] {
	case "exit":
		return &Exit{StandardIO: StandardIO{}}
	case "echo":
		return &Echo{StandardIO: StandardIO{}, Args: args[1:]}
	case "pwd":
		return &Pwd{StandardIO: StandardIO{}, Args: args[1:]}
	case "type":
		return &Type{StandardIO: StandardIO{}, Args: args[1:]}
	case "cd":
		return &Cd{StandardIO: StandardIO{}, Args: args[1:]}
	case "history":
		return &History{StandardIO: StandardIO{}, Args: args[1:]}
	default:
		return &Executable{Executable: args[0], Args: args[1:]}
	}
}

func ParseCommand(input string, inputReader *shellIo.InputReader) ShellCommand {
	// tokenize handles parsing ">", ">>", etc.
	tokens, stdoutPath, appendStdout, stderrPath, appendStderr := utils.Tokenize(input)

	cmd := CreateCommand(tokens, inputReader)
	if cmd == nil {
		return nil
	}

	// Handle STDOUT Redirection
	if stdoutPath != "" {
		flags := os.O_RDWR | os.O_CREATE
		if appendStdout {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(stdoutPath, flags, 0644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error opening stdout file:", err)
			return nil
		}
		cmd.SetStdout(f)
		cmd.SetStdoutRedirected(true)
	}

	// Handle STDERR Redirection
	if stderrPath != "" {
		flags := os.O_RDWR | os.O_CREATE
		if appendStderr {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(stderrPath, flags, 0644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error opening stderr file:", err)
			return nil
		}
		cmd.SetStderr(f)
		cmd.SetStderrRedirected(true)
	}

	return cmd
}
