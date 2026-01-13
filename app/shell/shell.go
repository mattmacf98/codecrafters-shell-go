package shell

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/codecrafters-io/shell-starter-go/app/command"
	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
	"github.com/codecrafters-io/shell-starter-go/app/utils"
)

type Shell struct {
	inputReader *shellIo.InputReader
}

func NewShell() *Shell {
	return &Shell{inputReader: shellIo.NewInputReader()}
}

func (s *Shell) Run() {
	for {
		fmt.Print("$ ")
		input := s.readInput()
		s.executePipeline(input)
	}
}

func (s *Shell) readInput() string {
	input := s.inputReader.Read()
	return input
}

func (s *Shell) executePipeline(rawInput string) {
	rawCommands := utils.SplitByPipe(rawInput)
	if len(rawCommands) == 0 {
		return
	}

	// Parse all commands
	var commands []command.ShellCommand
	for _, rawCmd := range rawCommands {
		cmd := command.ParseCommand(rawCmd, s.inputReader.History)
		if cmd == nil {
			return
		}
		s.inputReader.AddHistory(rawCmd)
		commands = append(commands, cmd)
	}

	var wg sync.WaitGroup

	// 'nextStdin' carries the Read-end of the pipe to the NEXT command.
	// Initial input is os.Stdin.
	var nextStdin io.Reader = os.Stdin

	for i, cmd := range commands {
		// 1. SETUP STDIN
		// Always take from the chain (either os.Stdin or previous pipe)
		cmd.SetStdin(nextStdin)
		// 2. SETUP STDOUT
		var pipeWriter *os.File
		if i < len(commands)-1 {
			r, w, err := os.Pipe()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Pipe error:", err)
				return
			}

			// ...BUT if user already redirected to a file, we respect that.
			if cmd.GetStdoutRedirected() {
				// We keep the file as stdout.
				// We must close the pipe writer immediately because nothing will write to it.
				// The next command (r) will read EOF immediately.
				w.Close()
			} else {
				// Normal case: pipe output
				cmd.SetStdout(w)
				pipeWriter = w // We must close this after execution
			}

			// The next command reads from this pipe
			nextStdin = r

		} else {
			// This IS the last command.
			// If no file redirection, output to console.
			if !cmd.GetStdoutRedirected() {
				cmd.SetStdout(os.Stdout)
			}
		}

		// 3. SETUP STDERR
		// Pipes usually don't carry stderr. Default to console if not redirected.
		if !cmd.GetStderrRedirected() {
			cmd.SetStderr(os.Stderr)
		}

		wg.Add(1)
		go func(c command.ShellCommand, w *os.File) {
			defer wg.Done()
			c.Execute(s.inputReader.History)

			// Close the pipe writer so the NEXT command stops waiting for input.
			if w != nil {
				w.Close()
			}
		}(cmd, pipeWriter)
	}

	wg.Wait()
}
