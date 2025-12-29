package command

var builtinCommands = []string{"exit", "echo", "type", "pwd"}

type ShellCommand interface {
	Execute() string
}
