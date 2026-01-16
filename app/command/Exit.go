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

	histFile := os.Getenv("HISTFILE")
	if histFile != "" {
		if _, err := os.Stat(histFile); os.IsNotExist(err) {
			inputReader.WriteHistoryToFile(os.Getenv("HISTFILE"))
		} else {
			inputReader.AppendHistoryToFile(os.Getenv("HISTFILE"))
		}
	}

	os.Exit(0)
	return nil
}
func (e *Exit) GetType() string {
	return "exit is a shell builtin"
}
