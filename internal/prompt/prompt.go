package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jalet/powercode/internal/paths"
)

// String reads a single line from scanner, printing label first.
func String(scanner *bufio.Scanner, label string) string {
	fmt.Printf("%s: ", label)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

// Folders prompts the user to enter one or more folder paths interactively.
// It requires at least one valid path. An empty line finishes input.
func Folders(scanner *bufio.Scanner) ([]string, error) {
	wd, _ := os.Getwd()
	fmt.Println("Enter folder paths to mount (one per line, empty line to finish).")
	fmt.Printf("Press Enter after each path. Current directory: %s\n", wd)

	var result []string
	for {
		fmt.Print("  folder: ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			if len(result) == 0 {
				fmt.Println("At least one folder is required.")
				continue
			}
			break
		}
		abs, err := paths.ResolveOne(line)
		if err != nil {
			fmt.Printf("  warning: %v — skipping\n", err)
			continue
		}
		result = append(result, abs)
		fmt.Printf("  ✓ added %s\n", abs)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no folders provided")
	}
	return result, nil
}
