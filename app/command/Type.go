package command

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

type Type struct {
	StandardIO
	Args []string
}

func (t *Type) Execute(inputReader *shellIo.InputReader) error {
	t.ensureDefaults()

	command := CreateCommand(t.Args, inputReader)
	if command != nil {
		fmt.Fprintln(t.stdout, command.GetType())
	}

	return nil
}
func (t *Type) GetType() string {
	return "type is a shell builtin"
}
