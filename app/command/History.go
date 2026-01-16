package command

import (
	"fmt"
	"strconv"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

type History struct {
	StandardIO
	Args []string
}

func (h *History) Execute(inputReader *shellIo.InputReader) error {
	h.ensureDefaults()
	count := len(inputReader.History)
	if len(h.Args) > 0 {
		if h.Args[0] == "-r" {
			filePath := h.Args[1]
			err := inputReader.ReadHistoryFromFile(filePath)
			if err != nil {
				fmt.Fprintln(h.stderr, "history: cannot read file:", err)
				return fmt.Errorf("failed to read file: %v", err)
			}
			return nil
		} else if h.Args[0] == "-w" {
			filePath := h.Args[1]
			err := inputReader.WriteHistoryToFile(filePath)
			if err != nil {
				fmt.Fprintln(h.stderr, "history: cannot write to file:", err)
				return fmt.Errorf("failed to write file: %v", err)
			}
			return nil
		} else if h.Args[0] == "-a" {
			filePath := h.Args[1]
			err := inputReader.AppendHistoryToFile(filePath)
			if err != nil {
				fmt.Fprintln(h.stderr, "history: cannot append to file:", err)
				return fmt.Errorf("failed to append file: %v", err)
			}
			return nil
		} else {
			count, _ = strconv.Atoi(h.Args[0])
		}
	}

	for i := 0; i < count; i++ {
		index := len(inputReader.History) - count + i
		fmt.Fprintf(h.stdout, "  %d  %s\n", index+1, inputReader.History[index])
	}

	return nil
}

func (h *History) GetType() string {
	return "history is a shell builtin"
}
