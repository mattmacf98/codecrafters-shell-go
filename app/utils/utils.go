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

func GetHomeDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
