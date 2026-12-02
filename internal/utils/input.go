package utils

import (
	"os"
	"strings"
)

func ReadRaw(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(b), "\r\n")
}

func ReadLines(path string) []string {
	raw := ReadRaw(path)
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}