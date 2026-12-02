package readme

import (
	"fmt"
	"os"
	"strings"
)

// ReplaceSection replaces the text between <!-- START:name --> and <!-- END:name --> markers.
func ReplaceSection(content, name, replacement string) (string, error) {
	startMarker := fmt.Sprintf("<!-- START:%s -->", name)
	endMarker := fmt.Sprintf("<!-- END:%s -->", name)

	startIdx := strings.Index(content, startMarker)
	if startIdx < 0 {
		return "", fmt.Errorf("missing start marker %q", startMarker)
	}
	endIdx := strings.Index(content[startIdx:], endMarker)
	if endIdx < 0 {
		return "", fmt.Errorf("missing end marker %q", endMarker)
	}
	endIdx += startIdx

	var b strings.Builder
	b.WriteString(content[:startIdx+len(startMarker)])
	b.WriteString("\n")
	b.WriteString(strings.TrimRight(replacement, "\n"))
	b.WriteString("\n")
	b.WriteString(content[endIdx:])
	return b.String(), nil
}

// UpdateFile applies multiple marker replacements to a markdown file on disk.
func UpdateFile(path string, sections map[string]string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(raw)
	for name, body := range sections {
		content, err = ReplaceSection(content, name, body)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
