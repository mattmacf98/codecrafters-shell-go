package io

import (
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

var builtinCommands = []string{"exit", "echo"}

type InputReader struct {
	//TODO: make this a trie for faster autocomplete
	autocompleteCommands []string
}

func NewInputReader() *InputReader {
	executablePaths := utils.GetPaths()
	executableCommands := builtinCommands
	for _, path := range executablePaths {
		executableCommands = append(executableCommands, utils.GetExecutablesInPath(path)...)
	}

	return &InputReader{autocompleteCommands: executableCommands}
}

func (r *InputReader) Read() string {
	var err error
	var input string

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		panic(err)
	}
	defer term.Restore(fd, oldState)

inputLoop:
	for {
		b := make([]byte, 1)
		os.Stdin.Read(b)
		switch b[0] {
		// backspace
		case '\x7f':
			os.Stdout.Write([]byte("\b \b"))
			// fix Out of boundary bug
			input = input[:len(input)-1]
			b[0] = 0
		// enter
		case '\r', '\n':
			os.Stdout.Write([]byte("\r\n"))
			break inputLoop
		// ctrl+c
		case '\x03':
			os.Exit(1)
		case '\t':
			for _, key := range r.autocompleteCommands {
				if strings.HasPrefix(key, input) {
					strings.Index(key, input)
					os.Stdout.Write([]byte(key[len(input):] + " "))
					input = key + " "
					b[0] = 0
					break
				}
			}
			os.Stdout.Write([]byte("\x07"))
		default:
			os.Stdout.Write(b)
		}

		if b[0] != 0 {
			input += string(b[0])
		}
	}

	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	return input
}
