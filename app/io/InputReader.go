package io

import (
	"os"
	"sort"
	"strings"

	"golang.org/x/term"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

var builtinCommands = []string{"exit", "echo"}

type InputReader struct {
	//TODO: make this a trie for faster autocomplete
	autocompleteCommands []string
	lastStdout           []byte
}

func NewInputReader() *InputReader {
	executablePaths := utils.GetPaths()
	executableSet := make(map[string]struct{})
	for _, cmd := range builtinCommands {
		executableSet[cmd] = struct{}{}
	}
	for _, path := range executablePaths {
		for _, exe := range utils.GetExecutablesInPath(path) {
			executableSet[exe] = struct{}{}
		}
	}
	executableCommands := make([]string, 0, len(executableSet))
	for exe := range executableSet {
		executableCommands = append(executableCommands, exe)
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
			r.writeToStdout([]byte("\b \b"))
			// fix Out of boundary bug
			input = input[:len(input)-1]
			b[0] = 0
		// enter
		case '\r', '\n':
			r.writeToStdout([]byte("\r\n"))
			break inputLoop
		// ctrl+c
		case '\x03':
			os.Exit(1)
		case '\t':
			autocompleteCandidates := []string{}
			for _, key := range r.autocompleteCommands {
				if strings.HasPrefix(key, input) {
					autocompleteCandidates = append(autocompleteCandidates, key)
				}
			}

			if len(autocompleteCandidates) == 1 {
				r.writeToStdout([]byte(autocompleteCandidates[0][len(input):] + " "))
				input = autocompleteCandidates[0] + " "
			}

			sort.Strings(autocompleteCandidates)

			b[0] = 0
			if len(r.lastStdout) > 0 && r.lastStdout[0] == '\x07' {
				commandsMessage := strings.TrimSpace(strings.Join(autocompleteCandidates, "  "))
				r.writeToStdout([]byte("\r\n"))
				r.writeToStdout([]byte(commandsMessage))
				r.writeToStdout([]byte("\r\n"))
				r.writeToStdout([]byte("$ " + strings.TrimSpace(input)))
			} else {
				r.writeToStdout([]byte("\x07"))
			}
		default:
			r.writeToStdout(b)
		}

		if b[0] != 0 {
			input += string(b[0])
		}
	}

	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	return input
}

func (r *InputReader) writeToStdout(content []byte) {
	r.lastStdout = content
	os.Stdout.Write(content)
}
