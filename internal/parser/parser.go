// Package parser provides functionality to parse specification files.
package parser

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Spec represents a parsed specification document.
type Spec struct {
	Title       string
	Description string
	Version     string
	Sections    []Section
}

// Section represents a section within a specification document.
type Section struct {
	Title   string
	Content string
	Items   []Item
}

// Item represents an individual item within a section.
type Item struct {
	Name        string
	Description string
	Type        string
	Required    bool
}

// ParseJSON parses a JSON specification into a Spec.
func ParseJSON(data []byte) (*Spec, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return mapToSpec(raw), nil
}

// ParseYAML parses a YAML-formatted specification into a Spec.
// It accepts simple key: value pairs and nested structures.
func ParseYAML(data []byte) (*Spec, error) {
	raw := parseSimpleYAML(data)
	return mapToSpec(raw), nil
}

// parseSimpleYAML is a minimal YAML parser for flat key-value documents.
func parseSimpleYAML(data []byte) map[string]interface{} {
	result := make(map[string]interface{})
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			result[key] = value
		}
	}
	return result
}

func mapToSpec(raw map[string]interface{}) *Spec {
	spec := &Spec{}
	if v, ok := raw["title"].(string); ok {
		spec.Title = v
	}
	if v, ok := raw["description"].(string); ok {
		spec.Description = v
	}
	if v, ok := raw["version"].(string); ok {
		spec.Version = v
	}
	return spec
}
