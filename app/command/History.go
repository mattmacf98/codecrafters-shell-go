package command

import (
	"fmt"
)

type History struct {
	StandardIO
}

func (h *History) Execute(history []string) error {
	h.ensureDefaults()
	for i, cmd := range history {
		fmt.Fprintf(h.stdout, "  %d  %s\n", i+1, cmd)
	}

	return nil
}

func (h *History) GetType() string {
	return "history is a shell builtin"
}
