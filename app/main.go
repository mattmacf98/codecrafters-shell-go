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
)

func main() {
	for {
		fmt.Print("$ ")
		cmd, resp := eval()
		if cmd == Exit {
			break
		}
		fmt.Print(resp)
	}
}

func eval() (Command, string) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return CommandNotFound, fmt.Sprintf("error: %v\n", err)
	}
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")

	if input == "exit" {
		return Exit, ""
	}

	return CommandNotFound, fmt.Sprintf("%s: command not found\n", input)
}
