package main

import (
	"fmt"
	"os"
	"strings"
)

const charHeight = 8


func render(text, bannerName string) (string, error) {
	lines, err := loadBanner(bannerName)
	if err != nil {
		return "", err
	}
	return generateASCII(text, lines), nil
}


func loadBanner(name string) ([]string, error) {
	allowed := map[string]bool{
		"standard":   true,
		"shadow":     true,
		"thinkertoy": true,
	}
	if !allowed[name] {
		return nil, fmt.Errorf("unknown banner %q (choose standard, shadow, or thinkertoy)", name)
	}

	data, err := os.ReadFile("banners/" + name + ".txt")
	if err != nil {
		return nil, fmt.Errorf("cannot read banner %q: %w", name, err)
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(content, "\n"), nil
}


func generateASCII(text string, lines []string) string {
	paragraphs := strings.Split(text, `\n`)

	var sb strings.Builder

	for _, para := range paragraphs {
		if para == "" {
			sb.WriteByte('\n')
			continue
		}

		for row := 0; row < charHeight; row++ {
			for _, ch := range para {
				if ch < 32 || ch > 126 {
					continue
				}
				idx := int(ch-32)*9 + row
				if idx < len(lines) {
					sb.WriteString(lines[idx])
				}
			}
			sb.WriteByte('\n')
		}
	}

	return sb.String()
}