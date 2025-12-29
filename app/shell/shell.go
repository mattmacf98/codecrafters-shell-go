package shell

import (
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/command"
	"github.com/codecrafters-io/shell-starter-go/app/parser"
	"golang.org/x/term"
)

type Shell struct {
}

func NewShell() *Shell {
	return &Shell{}
}

var autocompleteCommands = []string{"exit", "echo"}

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

func (s *Shell) readInput() []parser.Token {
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
			for _, key := range autocompleteCommands {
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

	tokenParser := parser.NewTokenParser(input)
	return tokenParser.GetTokens()
}

func (s *Shell) eval(tokens []parser.Token) string {
	commandToken := tokens[0]
	argTokens := tokens[1:]

	stdOutRedirectIndex := -1
	stdErrRedirectIndex := -1
	stdOutAppendIndex := -1
	stdErrAppendIndex := -1
	for i, tok := range tokens {
		switch tok.Type {
		case parser.STD_OUT_REDIRECT:
			stdOutRedirectIndex = i
		case parser.STD_ERR_REDIRECT:
			stdErrRedirectIndex = i
		case parser.STD_OUT_APPEND:
			stdOutAppendIndex = i
		case parser.STD_ERR_APPEND:
			stdErrAppendIndex = i
		}
	}

	var stdOutRedirectPathToken *parser.Token = nil
	var stdErrRedirectPathToken *parser.Token = nil
	var stdOutAppendPathToken *parser.Token = nil
	var stdErrAppendPathToken *parser.Token = nil
	if stdOutRedirectIndex != -1 {
		stdOutRedirectPathToken = &tokens[stdOutRedirectIndex+1]
		argTokens = tokens[1:stdOutRedirectIndex]
	}
	if stdErrRedirectIndex != -1 {
		stdErrRedirectPathToken = &tokens[stdErrRedirectIndex+1]
		argTokens = tokens[1:stdErrRedirectIndex]
	}
	if stdOutAppendIndex != -1 {
		stdOutAppendPathToken = &tokens[stdOutAppendIndex+1]
		argTokens = tokens[1:stdOutAppendIndex]
	}
	if stdErrAppendIndex != -1 {
		stdErrAppendPathToken = &tokens[stdErrAppendIndex+1]
		argTokens = tokens[1:stdErrAppendIndex]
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
	} else if stdOutAppendPathToken != nil {
		content, err := os.ReadFile(stdOutAppendPathToken.Content)
		if err != nil {
			os.WriteFile(stdOutAppendPathToken.Content, []byte(result.StdOut), 0644)
		} else {
			os.WriteFile(stdOutAppendPathToken.Content, []byte(string(content)+result.StdOut), 0644)
		}
	} else {
		combinedOutput = result.StdOut
	}

	if stdErrRedirectPathToken != nil {
		os.WriteFile(stdErrRedirectPathToken.Content, []byte(result.StdErr), 0644)
	} else if stdErrAppendPathToken != nil {
		content, err := os.ReadFile(stdErrAppendPathToken.Content)
		if err != nil {
			os.WriteFile(stdErrAppendPathToken.Content, []byte(result.StdErr), 0644)
		} else {
			os.WriteFile(stdErrAppendPathToken.Content, []byte(string(content)+result.StdErr), 0644)
		}
	} else {
		combinedOutput += result.StdErr
	}

	return combinedOutput
}
