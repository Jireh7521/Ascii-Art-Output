package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	outputFile, remaining, err := parseFlags(args)
	if err != nil {
		printUsage()
		os.Exit(1)
	}

	if len(remaining) == 0 || len(remaining) > 2 {
		printUsage()
		os.Exit(1)
	}

	text := remaining[0]
	bannerName := "standard"
	if len(remaining) == 2 {
		bannerName = remaining[1]
	}

	result, err := render(text, bannerName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(result), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "Error writing file:", err)
			os.Exit(1)
		}
		return
	}

	fmt.Print(result)
}


func parseFlags(args []string) (outputFile string, remaining []string, err error) {
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, "--output="):
			val := strings.TrimPrefix(arg, "--output=")
			if val == "" {
				return "", nil, fmt.Errorf("--output requires a non-empty filename")
			}
			outputFile = val

		case arg == "--output":
			return "", nil, fmt.Errorf("--output flag must include a filename: --output=<fileName.txt>")

		case strings.HasPrefix(arg, "-"):
			return "", nil, fmt.Errorf("unknown flag: %s", arg)

		default:
			remaining = append(remaining, arg)
		}
	}
	return outputFile, remaining, nil
}

func printUsage() {
	fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
	fmt.Println()
	fmt.Println("EX: go run . --output=<fileName.txt> something standard")
}