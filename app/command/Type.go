package command

import (
	"fmt"
)

type Type struct {
	StandardIO
	Args []string
}

func (t *Type) Execute(history []string) error {
	t.ensureDefaults()

	command := CreateCommand(t.Args, history)
	if command != nil {
		fmt.Fprintln(t.stdout, command.GetType())
	}

	return nil
}
func (t *Type) GetType() string {
	return "type is a shell builtin"
}
