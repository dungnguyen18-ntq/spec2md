// Package converter provides functionality to convert specification files to Markdown.
package converter

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/dungnguyen18-ntq/spec2md/internal/parser"
)

// Convert takes raw specification file bytes and returns a Markdown string.
// It auto-detects the format (JSON or YAML) based on content.
func Convert(data []byte) (string, error) {
	var spec *parser.Spec
	var err error

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		spec, err = parser.ParseJSON(data)
	} else {
		spec, err = parser.ParseYAML(data)
	}
	if err != nil {
		return "", fmt.Errorf("parsing spec: %w", err)
	}

	return render(spec), nil
}

// render converts a parsed Spec to a Markdown string.
func render(spec *parser.Spec) string {
	var sb strings.Builder

	title := spec.Title
	if title == "" {
		title = "Specification"
	}
	fmt.Fprintf(&sb, "# %s\n", title)

	if spec.Version != "" {
		fmt.Fprintf(&sb, "\n**Version:** %s\n", spec.Version)
	}

	if spec.Description != "" {
		fmt.Fprintf(&sb, "\n%s\n", spec.Description)
	}

	for _, section := range spec.Sections {
		fmt.Fprintf(&sb, "\n## %s\n", section.Title)
		if section.Content != "" {
			fmt.Fprintf(&sb, "\n%s\n", section.Content)
		}
		if len(section.Items) > 0 {
			sb.WriteString("\n| Name | Type | Required | Description |\n")
			sb.WriteString("| ---- | ---- | -------- | ----------- |\n")
			for _, item := range section.Items {
				required := "No"
				if item.Required {
					required = "Yes"
				}
				fmt.Fprintf(&sb, "| %s | %s | %s | %s |\n",
					item.Name, item.Type, required, item.Description)
			}
		}
	}

	return sb.String()
}
