package shellIo

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"

	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

var builtinCommands = []string{"exit", "echo"}

type InputReader struct {
	//TODO: make this a trie for faster autocomplete
	autocompleteCommands []string
	lastStdout           []byte
	History              []string
	historyIndex         int
}

func NewInputReader() *InputReader {
	executablePaths := utils.GetPaths()
	executableSet := make(map[string]struct{})
	for _, cmd := range builtinCommands {
		executableSet[cmd] = struct{}{}
	}
	for _, path := range executablePaths {
		for _, exe := range utils.GetExecutablesInPath(path) {
			executableSet[exe] = struct{}{}
		}
	}
	executableCommands := make([]string, 0, len(executableSet))
	for exe := range executableSet {
		executableCommands = append(executableCommands, exe)
	}

	inputReader := &InputReader{autocompleteCommands: executableCommands, History: []string{}}
	inputReader.ReadHistoryFromFile(os.Getenv("HISTFILE"))
	return inputReader
}

func (r *InputReader) AddHistory(command string) {
	r.History = append(r.History, command)
	r.historyIndex = len(r.History)
}

func (r *InputReader) ClearHistory() {
	r.History = []string{}
	r.historyIndex = 0
}

func (r *InputReader) WriteHistoryToFile(filePath string) error {
	f, err := os.OpenFile(filePath, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "history: cannot write to file:", err)
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer f.Close()
	for _, cmd := range r.History {
		f.WriteString(cmd)
		f.WriteString("\n")
	}
	return nil
}

func (r *InputReader) AppendHistoryToFile(filePath string) error {
	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "history: cannot append to file:", err)
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer f.Close()
	for _, cmd := range r.History {
		f.WriteString(cmd)
		f.WriteString("\n")
	}
	r.ClearHistory()
	return nil
}

func (r *InputReader) ReadHistoryFromFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		r.History = append(r.History, line)
	}
	return nil
}

func (r *InputReader) Read() string {
	var err error
	var input string

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		panic(err)
	}
	defer term.Restore(fd, oldState)

inputLoop:
	for {
		b := make([]byte, 1)
		os.Stdin.Read(b)
		switch b[0] {
		// backspace
		case '\x7f':
			r.writeToStdout([]byte("\b \b"))
			// fix Out of boundary bug
			input = input[:len(input)-1]
			b[0] = 0
		// enter
		case '\r', '\n':
			r.writeToStdout([]byte("\r\n"))
			break inputLoop
		// up arrow (escape sequence: \x1b[A)
		case 27:
			b[0] = 0
			// Read the next two bytes for CSI sequence
			// Read the next two bytes for arrow key sequences
			seq := make([]byte, 2)
			n, err := os.Stdin.Read(seq)
			if err != nil || n != 2 {
				continue
			}

			// Arrow keys: ESC [ A/B/C/D
			if seq[0] == '[' {
				switch seq[1] {
				case 'A': // Up
					if r.historyIndex > 0 {
						for i := 0; i < len(input); i++ {
							r.writeToStdout([]byte("\b \b"))
						}
						input = r.History[r.historyIndex-1]
						r.writeToStdout([]byte(input))
						r.historyIndex--
					}
				case 'B': // Down
					if r.historyIndex < len(r.History)-1 {
						for i := 0; i < len(input); i++ {
							r.writeToStdout([]byte("\b \b"))
						}
						input = r.History[r.historyIndex+1]
						r.writeToStdout([]byte(input))
						r.historyIndex++
					}
				}
			}
		// ctrl+c
		case '\x03':
			os.Exit(1)
		case '\t':
			b[0] = 0
			autocompleteCandidates := []string{}
			for _, key := range r.autocompleteCommands {
				if strings.HasPrefix(key, input) {
					autocompleteCandidates = append(autocompleteCandidates, key)
				}
			}

			if len(autocompleteCandidates) == 1 {
				r.writeToStdout([]byte(autocompleteCandidates[0][len(input):] + " "))
				input = autocompleteCandidates[0] + " "
			}

			sort.Strings(autocompleteCandidates)

			LCS := utils.GetLCS(autocompleteCandidates)
			inputSoFar := strings.TrimSpace(input)
			if len(r.lastStdout) > 0 && r.lastStdout[0] == '\x07' && LCS == inputSoFar {
				commandsMessage := strings.TrimSpace(strings.Join(autocompleteCandidates, "  "))
				r.writeToStdout([]byte("\r\n"))
				r.writeToStdout([]byte(commandsMessage))
				r.writeToStdout([]byte("\r\n"))
				r.writeToStdout([]byte("$ " + strings.TrimSpace(input)))
			} else if LCS != inputSoFar && LCS != "" {
				r.writeToStdout([]byte(LCS[len(input):]))
				input = LCS
			}
			r.writeToStdout([]byte("\x07"))
		default:
			r.writeToStdout(b)
		}

		if b[0] != 0 {
			input += string(b[0])
		}
	}

	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	return input
}

func (r *InputReader) writeToStdout(content []byte) {
	r.lastStdout = content
	os.Stdout.Write(content)
}
