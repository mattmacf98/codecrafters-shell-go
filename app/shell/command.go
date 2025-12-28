package shell

type CommandType int

const (
	Exit CommandType = iota
	Echo
	Pwd
	Execute
	BuiltinType
	NonBuiltinType
	ExecutableNotFound
	CommandNotFound
)

type Command struct {
	Type CommandType
	Data any
}
