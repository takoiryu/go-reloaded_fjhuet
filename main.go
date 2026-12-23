package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func samePath(a, b string) bool {
	cleanA := filepath.Clean(a)
	cleanB := filepath.Clean(b)
	if cleanA == cleanB {
		return true
	}
	infoA, errA := os.Stat(cleanA)
	infoB, errB := os.Stat(cleanB)
	if errA == nil && errB == nil {
		return os.SameFile(infoA, infoB)
	}
	return false
}

func processContent(content string) string {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	for i, line := range lines {
		lines[i] = processLine(line)
	}
	return strings.Join(lines, "\n")
}

func run(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("Usage: %s <input> <output>", args[0])
	}
	inputPath := args[1]
	outputPath := args[2]

	if samePath(inputPath, outputPath) {
		return errors.New("Error: input and output files must be different")
	}

	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("Error: %w", err)
	}

	result := processContent(string(data))

	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("Error: %w", err)
	}
	return nil
}

func main() {
	if err := run(os.Args); err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, "Usage:") {
			fmt.Fprintln(os.Stderr, msg)
		} else if !strings.HasPrefix(msg, "Error:") {
			fmt.Fprintln(os.Stderr, "Error:", msg)
		} else {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	}
}
