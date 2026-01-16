package command

import (
	"fmt"
	"os"
	"strconv"
	"strings"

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
			data, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("failed to read file: %v", err)
			}
			for _, line := range strings.Split(string(data), "\n") {
				if line == "" {
					continue
				}
				inputReader.History = append(inputReader.History, line)
			}
			return nil
		} else if h.Args[0] == "-w" {
			filePath := h.Args[1]
			linesToWrite := []byte(strings.Join(inputReader.History, "\n"))
			linesToWrite = append(linesToWrite, '\n')
			err := os.WriteFile(filePath, linesToWrite, 0644)
			if err != nil {
				return fmt.Errorf("failed to write file: %v", err)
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
