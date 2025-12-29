package shell

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/command"
	"github.com/codecrafters-io/shell-starter-go/app/token"
)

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

func (s *Shell) readInput() []token.Token {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return []token.Token{}
	}
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	tokenParser := token.NewTokenParser(input)
	return tokenParser.GetTokens()
}

func (s *Shell) eval(tokens []token.Token) string {
	firstContent := ""
	secondContent := ""
	restContents := []string{}
	for i, token := range tokens {
		if i == 0 {
			firstContent = token.Content
		} else {
			if i == 1 {
				secondContent = token.Content
			}
			restContents = append(restContents, token.Content)
		}
	}

	switch firstContent {
	case "exit":
		return command.NewExitCommand().Execute()
	case "echo":
		return command.NewEchoCommand(strings.Join(restContents, " ")).Execute()
	case "pwd":
		return command.NewPwdCommand().Execute()
	case "type":
		return command.NewTypeCommand(secondContent).Execute()
	case "cd":
		return command.NewCdCommand(secondContent).Execute()
	default:
		return command.NewGenericCommand(firstContent, restContents).Execute()
	}
}
