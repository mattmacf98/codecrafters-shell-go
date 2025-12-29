package command

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/token"
)

type EchoCommand struct {
	Messages []token.Token
}

func NewEchoCommand(messages []token.Token) *EchoCommand {
	return &EchoCommand{Messages: messages}
}

func (c *EchoCommand) Execute() CommandResult {
	result := ""
	for _, message := range c.Messages {
		result += message.Content + " "
	}
	return CommandResult{StdOut: fmt.Sprintf("%s\n", strings.TrimSpace(result))}
}
