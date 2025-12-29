package command

import "fmt"

type EchoCommand struct {
	Message string
}

func NewEchoCommand(message string) *EchoCommand {
	return &EchoCommand{Message: message}
}

func (c *EchoCommand) Execute() string {
	return fmt.Sprintf("%s\n", c.Message)
}
