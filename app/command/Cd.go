package command

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type CdCommand struct {
	Directory string
}

func NewCdCommand(directory string) *CdCommand {
	return &CdCommand{Directory: directory}
}

func (c *CdCommand) Execute() string {
	resolvedDirectory := c.Directory
	if resolvedDirectory == "~" {
		resolvedDirectory = utils.GetHomeDirectory()
	}
	err := os.Chdir(resolvedDirectory)
	if err != nil {
		return fmt.Sprintf("cd: %v: No such file or directory\n", c.Directory)
	}
	return ""
}
