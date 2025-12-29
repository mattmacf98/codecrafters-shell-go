package shell

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/codecrafters-io/shell-starter-go/app/command"
)

var builtins = []string{"exit", "echo", "type", "pwd"}

type Shell struct {
}

func NewShell() *Shell {
	return &Shell{}
}

func (s *Shell) Run() {
	for {
		fmt.Print("$ ")
		input := s.readInput()
		output := s.eval(input)
		if len(output) > 0 {
			fmt.Print(output)
		}
	}
}

func (s *Shell) readInput() string {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	resultInputParts := []string{}
	currentPart := ""
	inQuote := false
	for _, char := range input {
		if char == '\'' {
			inQuote = !inQuote
		} else if !unicode.IsSpace(char) || inQuote {
			currentPart += string(char)
		} else {
			if len(currentPart) > 0 {
				resultInputParts = append(resultInputParts, currentPart)
			}
			currentPart = ""
		}
	}
	if currentPart != "" {
		resultInputParts = append(resultInputParts, currentPart)
	}

	return strings.Join(resultInputParts, " ")
}

func (s *Shell) eval(input string) string {
	parts := strings.Split(input, " ")

	switch parts[0] {
	case "exit":
		return command.NewExitCommand().Execute()
	case "echo":
		return command.NewEchoCommand(strings.Join(parts[1:], " ")).Execute()
	case "pwd":
		return command.NewPwdCommand().Execute()
	case "type":
		return command.NewTypeCommand(parts[1]).Execute()
	case "cd":
		return command.NewCdCommand(parts[1]).Execute()
	default:
		return command.NewGenericCommand(parts[0], parts[1:]).Execute()
	}
}
