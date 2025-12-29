package command

import (
	"fmt"
	"os"
)

type PwdCommand struct {
}

func NewPwdCommand() *PwdCommand {
	return &PwdCommand{}
}

func (c *PwdCommand) Execute() string {
	dir, _ := os.Getwd()
	return fmt.Sprintf("%s\n", dir)
}
