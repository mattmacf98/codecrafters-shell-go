package command

import (
	"fmt"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type GenericCommand struct {
	Executable string
	FullPath   *string
	Args       []string
}

func NewGenericCommand(executable string, args []string) *GenericCommand {
	fullPath := utils.FindExecutable(executable)
	return &GenericCommand{Executable: executable, FullPath: fullPath, Args: args}
}

func (c *GenericCommand) Execute() string {
	if c.FullPath == nil {
		return fmt.Sprintf("%s: command not found\n", c.Executable)
	}
	cmd := exec.Command(*c.FullPath, c.Args...)
	cmd.Args[0] = c.Executable
	fmt.Println("executing command", c.Executable, c.Args)
	output, _ := cmd.CombinedOutput()
	return fmt.Sprintf("%s", output)
}
