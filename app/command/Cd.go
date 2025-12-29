package command

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/token"
	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type CdCommand struct {
	argsTokens []token.Token
}

func NewCdCommand(argsTokens []token.Token) *CdCommand {
	return &CdCommand{argsTokens: argsTokens}
}

func (c *CdCommand) Execute() CommandResult {
	directoryToken := c.argsTokens[0]
	resolvedDirectory := directoryToken.Content
	if resolvedDirectory == "~" {
		resolvedDirectory = utils.GetHomeDirectory()
	}
	err := os.Chdir(resolvedDirectory)
	if err != nil {
		return CommandResult{StdErr: fmt.Sprintf("cd: %v: No such file or directory\n", resolvedDirectory)}
	}
	return CommandResult{}
}
