package command

import "os"

type ExitCommand struct {
}

func NewExitCommand() *ExitCommand {
	return &ExitCommand{}
}

func (c *ExitCommand) Execute() string {
	os.Exit(0)
	return ""
}
