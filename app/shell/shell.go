package shell

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var builtins = []string{"exit", "echo", "type", "pwd"}

type Shell struct {
	paths []string
}

func NewShell() *Shell {
	return &Shell{
		paths: strings.Split(os.Getenv("PATH"), string(os.PathListSeparator)),
	}
}

func (s *Shell) Run() {
	for {
		fmt.Print("$ ")
		input := s.readInput()
		cmd := s.eval(input)
		output := s.respond(cmd)
		if len(output) > 0 {
			fmt.Print(output)
		}
	}
}

func (s *Shell) readInput() string {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")
	return input
}

func (s *Shell) findExecutable(executable string) *string {
	for _, path := range s.paths {
		fullPath := filepath.Join(path, executable)
		if info, err := os.Stat(fullPath); err == nil {
			if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
				return &fullPath
			}
		}
	}
	return nil
}

func (s *Shell) respond(cmd Command) string {
	switch cmd.Type {
	case Exit:
		os.Exit(0)
		return ""
	case Echo:
		return fmt.Sprintf("%s\n", cmd.Data)
	case Pwd:
		dir, _ := os.Getwd()
		return fmt.Sprintf("%s\n", dir)
	case BuiltinType:
		return fmt.Sprintf("%s is a shell builtin\n", cmd.Data)
	case NonBuiltinType:
		return fmt.Sprintf("%s is %s\n", cmd.Data.(map[string]string)["executable"], cmd.Data.(map[string]string)["fullPath"])
	case ExecutableNotFound:
		return fmt.Sprintf("%s: not found\n", cmd.Data)
	case Execute:
		return s.execute(cmd.Data.(map[string]string)["executable"], cmd.Data.(map[string]string)["fullPath"], strings.Split(cmd.Data.(map[string]string)["args"], " "))
	default:
		return fmt.Sprintf("%s: command not found\n", cmd.Data)
	}
}

func (s *Shell) eval(input string) Command {
	parts := strings.Split(input, " ")

	switch parts[0] {
	case "exit":
		return Command{Type: Exit, Data: nil}
	case "echo":
		return Command{Type: Echo, Data: strings.Join(parts[1:], " ")}
	case "pwd":
		return Command{Type: Pwd, Data: nil}
	case "type":
		next := parts[1]
		if slices.Contains(builtins, next) {
			return Command{Type: BuiltinType, Data: next}
		} else {
			fullPath := s.findExecutable(next)
			if fullPath != nil {
				return Command{Type: NonBuiltinType, Data: map[string]string{"executable": next, "fullPath": *fullPath}}
			}
		}
		return Command{Type: ExecutableNotFound, Data: next}
	default:
		found_executable := s.findExecutable(parts[0])
		if found_executable != nil {
			return Command{Type: Execute, Data: map[string]string{"executable": parts[0], "fullPath": *found_executable, "args": strings.Join(parts[1:], " ")}}
		}
		return Command{Type: CommandNotFound, Data: parts[0]}
	}
}

func (s *Shell) execute(executable string, fullPath string, args []string) string {
	cmd := exec.Command(fullPath, args...)
	cmd.Args[0] = executable
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("error: %v", err)

	}
	return fmt.Sprintf("%s", output)
}
