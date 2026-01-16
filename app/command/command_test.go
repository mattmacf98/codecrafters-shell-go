package command

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/app/shellIo"
)

// evalSymlinks resolves symlinks in a path (helps with macOS /var -> /private/var)
func evalSymlinks(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}

// ==================== Echo Tests ====================

func TestEcho_HappyPath(t *testing.T) {
	var stdout bytes.Buffer
	echo := &Echo{Args: []string{"hello", "world"}}
	echo.SetStdout(&stdout)

	err := echo.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := strings.TrimSpace(stdout.String()); got != "hello world" {
		t.Errorf("expected 'hello world', got '%s'", got)
	}
}

func TestEcho_EmptyArgs(t *testing.T) {
	var stdout bytes.Buffer
	echo := &Echo{Args: []string{}}
	echo.SetStdout(&stdout)

	err := echo.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := strings.TrimSpace(stdout.String()); got != "" {
		t.Errorf("expected empty output, got '%s'", got)
	}
}

func TestEcho_GetType(t *testing.T) {
	echo := &Echo{}
	if echo.GetType() != "echo is a shell builtin" {
		t.Errorf("expected 'echo is a shell builtin', got '%s'", echo.GetType())
	}
}

// ==================== Cd Tests ====================

func TestCd_HappyPath(t *testing.T) {
	// Save original directory to restore later
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	// Create a temp directory to cd into
	tempDir := t.TempDir()

	var stderr bytes.Buffer
	cd := &Cd{Args: []string{tempDir}}
	cd.SetStderr(&stderr)

	err := cd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if stderr.Len() > 0 {
		t.Errorf("expected no stderr output, got '%s'", stderr.String())
	}

	currentDir, _ := os.Getwd()
	// Resolve symlinks for comparison (e.g., /var -> /private/var on macOS)
	expectedDir, _ := evalSymlinks(tempDir)
	actualDir, _ := evalSymlinks(currentDir)
	if actualDir != expectedDir {
		t.Errorf("expected to be in '%s', but in '%s'", expectedDir, actualDir)
	}
}

func TestCd_FailPath_NonExistentDir(t *testing.T) {
	var stderr bytes.Buffer
	cd := &Cd{Args: []string{"/nonexistent/path/that/does/not/exist"}}
	cd.SetStderr(&stderr)

	err := cd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error (cd handles internally), got %v", err)
	}
	if !strings.Contains(stderr.String(), "No such file or directory") {
		t.Errorf("expected 'No such file or directory' in stderr, got '%s'", stderr.String())
	}
}

func TestCd_HomeDirectory(t *testing.T) {
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	var stderr bytes.Buffer
	cd := &Cd{Args: []string{"~"}}
	cd.SetStderr(&stderr)

	err := cd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	homeDir, _ := os.UserHomeDir()
	currentDir, _ := os.Getwd()
	// Resolve symlinks for comparison
	expectedDir, _ := evalSymlinks(homeDir)
	actualDir, _ := evalSymlinks(currentDir)
	if actualDir != expectedDir {
		t.Errorf("expected to be in home dir '%s', but in '%s'", expectedDir, actualDir)
	}
}

func TestCd_GetType(t *testing.T) {
	cd := &Cd{}
	if cd.GetType() != "cd is a shell builtin" {
		t.Errorf("expected 'cd is a shell builtin', got '%s'", cd.GetType())
	}
}

// ==================== Pwd Tests ====================

func TestPwd_HappyPath(t *testing.T) {
	var stdout bytes.Buffer
	pwd := &Pwd{}
	pwd.SetStdout(&stdout)

	err := pwd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedDir, _ := os.Getwd()
	if got := strings.TrimSpace(stdout.String()); got != expectedDir {
		t.Errorf("expected '%s', got '%s'", expectedDir, got)
	}
}

func TestPwd_GetType(t *testing.T) {
	pwd := &Pwd{}
	if pwd.GetType() != "pwd is a shell builtin" {
		t.Errorf("expected 'pwd is a shell builtin', got '%s'", pwd.GetType())
	}
}

// ==================== Type Tests ====================

func TestType_HappyPath_Builtin(t *testing.T) {
	var stdout bytes.Buffer
	typeCmd := &Type{Args: []string{"echo"}}
	typeCmd.SetStdout(&stdout)

	err := typeCmd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := strings.TrimSpace(stdout.String()); got != "echo is a shell builtin" {
		t.Errorf("expected 'echo is a shell builtin', got '%s'", got)
	}
}

func TestType_FailPath_UnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	typeCmd := &Type{Args: []string{"nonexistentcommand123456"}}
	typeCmd.SetStdout(&stdout)

	err := typeCmd.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(stdout.String(), "not found") {
		t.Errorf("expected 'not found' in output, got '%s'", stdout.String())
	}
}

func TestType_GetType(t *testing.T) {
	typeCmd := &Type{}
	if typeCmd.GetType() != "type is a shell builtin" {
		t.Errorf("expected 'type is a shell builtin', got '%s'", typeCmd.GetType())
	}
}

// ==================== Executable Tests ====================

func TestExecutable_HappyPath_NonBuiltin(t *testing.T) {
	var stdout bytes.Buffer
	// Use 'ls' which is a typical non-builtin executable found on most systems
	exec := &Executable{Executable: "ls", Args: []string{}}
	exec.SetStdout(&stdout)

	err := exec.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	output := strings.TrimSpace(stdout.String())
	if output == "" {
		t.Errorf("expected some output from 'ls', got empty string")
	}
}

func TestExecutable_FailPath_CommandNotFound(t *testing.T) {
	var stderr bytes.Buffer
	exec := &Executable{Executable: "nonexistentcommand123456", Args: []string{}}
	exec.SetStderr(&stderr)

	err := exec.Execute(shellIo.NewInputReader())

	if err != nil {
		t.Fatalf("expected no error (handled internally), got %v", err)
	}
	if !strings.Contains(stderr.String(), "command not found") {
		t.Errorf("expected 'command not found' in stderr, got '%s'", stderr.String())
	}
}

// ==================== CreateCommand Tests ====================

func TestCreateCommand_Echo(t *testing.T) {
	cmd := CreateCommand([]string{"echo", "hello"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Echo); !ok {
		t.Errorf("expected *Echo, got %T", cmd)
	}
}

func TestCreateCommand_Cd(t *testing.T) {
	cmd := CreateCommand([]string{"cd", "/tmp"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Cd); !ok {
		t.Errorf("expected *Cd, got %T", cmd)
	}
}

func TestCreateCommand_Pwd(t *testing.T) {
	cmd := CreateCommand([]string{"pwd"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Pwd); !ok {
		t.Errorf("expected *Pwd, got %T", cmd)
	}
}

func TestCreateCommand_Type(t *testing.T) {
	cmd := CreateCommand([]string{"type", "echo"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Type); !ok {
		t.Errorf("expected *Type, got %T", cmd)
	}
}

func TestCreateCommand_Exit(t *testing.T) {
	cmd := CreateCommand([]string{"exit"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Exit); !ok {
		t.Errorf("expected *Exit, got %T", cmd)
	}
}

func TestCreateCommand_Executable(t *testing.T) {
	cmd := CreateCommand([]string{"ls", "-la"}, shellIo.NewInputReader())
	if cmd == nil {
		t.Fatal("expected command, got nil")
	}
	if _, ok := cmd.(*Executable); !ok {
		t.Errorf("expected *Executable, got %T", cmd)
	}
}

func TestCreateCommand_EmptyArgs(t *testing.T) {
	cmd := CreateCommand([]string{}, shellIo.NewInputReader())
	if cmd != nil {
		t.Errorf("expected nil for empty args, got %T", cmd)
	}
}

// ==================== Exit Tests ====================

func TestExit_GetType(t *testing.T) {
	exit := &Exit{}
	if exit.GetType() != "exit is a shell builtin" {
		t.Errorf("expected 'exit is a shell builtin', got '%s'", exit.GetType())
	}
}

// Note: Exit.Execute() calls os.Exit(0) which terminates the process,
// so we can't easily test it without subprocess testing patterns.

// ==================== StandardIO Tests ====================

func TestStandardIO_SettersAndGetters(t *testing.T) {
	sio := &StandardIO{}

	var stdin, stdout, stderr bytes.Buffer
	sio.SetStdin(&stdin)
	sio.SetStdout(&stdout)
	sio.SetStderr(&stderr)

	sio.SetStdoutRedirected(true)
	sio.SetStderrRedirected(true)

	if !sio.GetStdoutRedirected() {
		t.Error("expected stdout redirected to be true")
	}
	if !sio.GetStderrRedirected() {
		t.Error("expected stderr redirected to be true")
	}
}
