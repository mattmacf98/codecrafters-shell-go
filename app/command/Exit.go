package command

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

type Exit struct {
	StandardIO
}

func (e *Exit) Execute(inputReader *shellIo.InputReader) error {
	e.ensureDefaults()

	// inputReader.AppendHistoryToFile(os.Getenv("HISTFILE"))
	os.Exit(0)
	return nil
}
func (e *Exit) GetType() string {
	return "exit is a shell builtin"
}
