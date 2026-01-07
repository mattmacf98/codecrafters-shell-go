package utils

import (
	"os"
	"path/filepath"
	"strings"
)

func FindExecutable(executable string) *string {
	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	for _, path := range paths {
		fullPath := filepath.Join(path, executable)
		if info, err := os.Stat(fullPath); err == nil {
			if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
				return &fullPath
			}
		}
	}
	return nil
}

func GetPaths() []string {
	return strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
}

func GetExecutablesInPath(path string) []string {
	executables := []string{}
	files, err := os.ReadDir(path)
	if err != nil {
		return []string{}
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if info, err := os.Stat(filepath.Join(path, file.Name())); err == nil {
			if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
				executables = append(executables, file.Name())
			}
		}
	}
	return executables
}

func GetHomeDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

func GetLCS(words []string) string {
	if len(words) == 0 {
		return ""
	}
	if len(words) == 1 {
		return words[0]
	}

	firstWord := words[0]
	restWords := words[1:]

	LCS := ""
	for i := 0; i < len(firstWord); i++ {
		for _, word := range restWords {
			if word[i] != firstWord[i] {
				return LCS
			}
		}
		LCS += string(firstWord[i])
	}
	return LCS
}

func SplitByPipe(input string) []string {
	var commands []string
	var current strings.Builder
	inQuote := false
	inDoubleQuote := false

	for i := 0; i < len(input); i++ {
		char := input[i]
		if char == '\'' && !inDoubleQuote {
			inQuote = !inQuote
		} else if char == '"' && !inQuote {
			inDoubleQuote = !inDoubleQuote
		}

		if char == '|' && !inQuote && !inDoubleQuote {
			if current.Len() > 0 {
				commands = append(commands, strings.TrimSpace(current.String()))
				current.Reset()
			}
		} else {
			current.WriteByte(char)
		}
	}
	if current.Len() > 0 {
		commands = append(commands, strings.TrimSpace(current.String()))
	}
	return commands
}

func Tokenize(input string) ([]string, string, bool, string, bool) {
	// Return values
	var args []string
	var stdout string
	var appendStdout bool
	var stderr string
	var appendStderr bool

	// Intermediate storage for the raw split
	var rawTokens []string

	// Use strings.Builder for efficient concatenation
	var currentToken strings.Builder

	inQuotes := false
	inBigQuotes := false

	// --- PHASE 1: Lexical Analysis (Split by spaces, handle quotes) ---
	for i := 0; i < len(input); i++ {
		char := input[i]

		if char == '\\' {
			if i+1 < len(input) {
				if inQuotes {
					currentToken.WriteByte(char)
				}
				if inBigQuotes {
					next := input[i+1]
					if next != '"' && next != '\\' && next != '`' && next != '$' && next != '\n' {
						currentToken.WriteByte(char)
					}
				}
				currentToken.WriteByte(input[i+1])
				i++
			} else {
				currentToken.WriteByte(char)
			}
			continue
		}

		if char == '"' && !inQuotes {
			inBigQuotes = !inBigQuotes
			continue
		} else if char == '\'' && !inBigQuotes {
			inQuotes = !inQuotes
			continue
		}

		if char == ' ' && !inQuotes && !inBigQuotes {
			if currentToken.Len() > 0 {
				rawTokens = append(rawTokens, currentToken.String())
				currentToken.Reset()
			}
		} else {
			currentToken.WriteByte(char)
		}
	}

	// Capture the final token if it exists
	if currentToken.Len() > 0 {
		rawTokens = append(rawTokens, currentToken.String())
	}

	// --- PHASE 2: Redirection Processing ---
	// Iterate through rawTokens. If we see a redirection symbol,
	// consume the NEXT token as the file, and do NOT add to args.
	for i := 0; i < len(rawTokens); i++ {
		token := rawTokens[i]

		switch token {
		case "1>", ">":
			if i+1 < len(rawTokens) {
				stdout = rawTokens[i+1]
				appendStdout = false
				i++ // Skip the filename so it isn't added to args
			}
		case ">>", "1>>":
			if i+1 < len(rawTokens) {
				stdout = rawTokens[i+1]
				appendStdout = true
				i++
			}
		case "2>":
			if i+1 < len(rawTokens) {
				stderr = rawTokens[i+1]
				appendStderr = false
				i++
			}
		case "2>>":
			if i+1 < len(rawTokens) {
				stderr = rawTokens[i+1]
				appendStderr = true
				i++
			}
		default:
			// If it's not a redirection operator or file, it's a command argument
			args = append(args, token)
		}
	}

	return args, stdout, appendStdout, stderr, appendStderr
}
