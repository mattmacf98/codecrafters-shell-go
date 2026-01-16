package command

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

type Echo struct {
	StandardIO
	Args []string
}

func (e *Echo) Execute(inputReader *shellIo.InputReader) error {
	e.ensureDefaults()

	fmt.Fprintln(e.stdout, strings.Join(e.Args, " "))
	return nil
}
func (e *Echo) GetType() string {
	return "echo is a shell builtin"
}
