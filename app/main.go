package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Command int

const (
	Exit Command = iota
	CommandNotFound
	ExecutableNotFound
	Echo
	Type
)

func main() {
	for {
		fmt.Print("$ ")
		input := readInput()
		cmd, parsedInput := eval(input)
		output := respond(cmd, parsedInput)
		fmt.Println(output)
	}
}

func readInput() string {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Sprintf("error: %v\n", err)
	}
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")
	return input
}

func respond(cmd Command, input string) string {
	switch cmd {
	case Exit:
		os.Exit(0)
		return ""
	case Echo:
		return fmt.Sprintf("%s", input)
	case Type:
		return fmt.Sprintf("%s is a shell builtin", input)
	case ExecutableNotFound:
		return fmt.Sprintf("%s: not found", input)
	default:
		return fmt.Sprintf("%s: command not found", input)
	}
}

func eval(input string) (Command, string) {
	parts := strings.Split(input, " ")

	switch parts[0] {
	case "exit":
		return Exit, ""
	case "echo":
		return Echo, strings.Join(parts[1:], " ")
	case "type":
		next := parts[1]
		if next == "echo" || next == "exit" || next == "type" {
			return Type, next
		}
		return ExecutableNotFound, next
	default:
		return CommandNotFound, parts[0]
	}
}
