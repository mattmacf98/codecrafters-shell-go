package command

import (
	"fmt"
	"slices"

	"github.com/codecrafters-io/shell-starter-go/app/token"
	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type TypeCommand struct {
	argsTokens []token.Token
}

func NewTypeCommand(argsTokens []token.Token) *TypeCommand {
	return &TypeCommand{argsTokens: argsTokens}
}

func (c *TypeCommand) Execute() CommandResult {
	commandToken := c.argsTokens[0]
	if slices.Contains(builtinCommands, commandToken.Content) {
		return CommandResult{StdOut: fmt.Sprintf("%s is a shell builtin\n", commandToken.Content)}
	} else {
		fullPath := utils.FindExecutable(commandToken.Content)
		if fullPath != nil {
			return CommandResult{StdOut: fmt.Sprintf("%s is %s\n", commandToken.Content, *fullPath)}
		} else {
			return CommandResult{StdErr: fmt.Sprintf("%s: not found\n", commandToken.Content)}
		}
	}
}
