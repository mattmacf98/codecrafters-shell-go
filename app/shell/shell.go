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

	stdOutRedirectIndex := -1
	stdErrRedirectIndex := -1
	for i, tok := range tokens {
		switch tok.Type {
		case token.STD_OUT_REDIRECT:
			stdOutRedirectIndex = i
		case token.STD_ERR_REDIRECT:
			stdErrRedirectIndex = i
		}
	}

	var stdOutRedirectPathToken *token.Token = nil
	var stdErrRedirectPathToken *token.Token = nil
	if stdOutRedirectIndex != -1 {
		stdOutRedirectPathToken = &tokens[stdOutRedirectIndex+1]
		argTokens = tokens[1:stdOutRedirectIndex]
	}
	if stdErrRedirectIndex != -1 {
		stdErrRedirectPathToken = &tokens[stdErrRedirectIndex+1]
		argTokens = tokens[1:stdErrRedirectIndex]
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
	if stdOutRedirectPathToken != nil {
		os.WriteFile(stdOutRedirectPathToken.Content, []byte(result.StdOut), 0644)
	} else {
		combinedOutput = result.StdOut
	}

	if stdErrRedirectPathToken != nil {
		os.WriteFile(stdErrRedirectPathToken.Content, []byte(result.StdErr), 0644)
	} else {
		combinedOutput += result.StdErr
	}

	return combinedOutput
}
