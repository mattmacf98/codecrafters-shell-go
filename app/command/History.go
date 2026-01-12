package command

import (
	"fmt"
	"strconv"
)

type History struct {
	StandardIO
	Args []string
}

func (h *History) Execute(history []string) error {
	h.ensureDefaults()
	count := len(history)
	if len(h.Args) > 0 {
		count, _ = strconv.Atoi(h.Args[0])
	}
	for i := 0; i < count; i++ {
		index := len(history) - count + i
		fmt.Fprintf(h.stdout, "  %d  %s\n", index+1, history[index])
	}

	return nil
}

func (h *History) GetType() string {
	return "history is a shell builtin"
}
