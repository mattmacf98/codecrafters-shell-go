package command

import (
	"fmt"
	"os"
)

type CdCommand struct {
	Directory string
}

func NewCdCommand(directory string) *CdCommand {
	return &CdCommand{Directory: directory}
}

func (c *CdCommand) Execute() string {
	err := os.Chdir(c.Directory)
	if err != nil {
		return fmt.Sprintf("cd: %v: No such file or directory\n", c.Directory)
	}
	return ""
}
