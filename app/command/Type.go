package command

import (
	"fmt"
	"slices"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type TypeCommand struct {
	Command string
}

func NewTypeCommand(command string) *TypeCommand {
	return &TypeCommand{Command: command}
}

func (c *TypeCommand) Execute() string {
	if slices.Contains(builtinCommands, c.Command) {
		return fmt.Sprintf("%s is a shell builtin\n", c.Command)
	} else {
		fullPath := utils.FindExecutable(c.Command)
		if fullPath != nil {
			return fmt.Sprintf("%s is %s\n", c.Command, *fullPath)
		} else {
			return fmt.Sprintf("%s: not found\n", c.Command)
		}
	}
}
