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
	commandToken := tokens[0]
	argTokens := tokens[1:]

	redirectIndex := -1
	for i, tok := range tokens {
		if tok.Type == token.STD_OUT_REDIRECT {
			redirectIndex = i
			break
		}
	}

	var redirectPathToken *token.Token = nil
	if redirectIndex != -1 {
		redirectPathToken = &tokens[redirectIndex+1]
		argTokens = tokens[1:redirectIndex]
	}

	var result command.CommandResult
	switch commandToken.Content {
	case "exit":
		result = command.NewExitCommand().Execute()
	case "echo":
		result = command.NewEchoCommand(argTokens).Execute()
	case "pwd":
		result = command.NewPwdCommand().Execute()
	case "type":
		result = command.NewTypeCommand(argTokens).Execute()
	case "cd":
		result = command.NewCdCommand(argTokens).Execute()
	default:
		result = command.NewGenericCommand(commandToken.Content, argTokens).Execute()
	}

	combinedOutput := ""
	if redirectPathToken != nil {
		os.WriteFile(redirectPathToken.Content, []byte(result.StdOut), 0644)
	} else {
		combinedOutput = result.StdOut
	}

	combinedOutput += result.StdErr
	return combinedOutput
}
