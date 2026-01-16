package command

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

type Pwd struct {
	StandardIO
	Args []string
}

func (p *Pwd) Execute(inputReader *shellIo.InputReader) error {
	p.ensureDefaults()

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(p.stderr, "Error retrieving current directory:", err)
		return err
	}
	fmt.Fprintln(p.stdout, dir)
	return nil
}
func (p *Pwd) GetType() string {
	return "pwd is a shell builtin"
}
