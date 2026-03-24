package parser_test

import (
	"testing"

	"github.com/dungnguyen18-ntq/spec2md/internal/parser"
)

func TestParseJSON(t *testing.T) {
	input := []byte(`{"title":"My API","description":"A test API","version":"1.0.0"}`)
	spec, err := parser.ParseJSON(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.Title != "My API" {
		t.Errorf("expected title %q, got %q", "My API", spec.Title)
	}
	if spec.Description != "A test API" {
		t.Errorf("expected description %q, got %q", "A test API", spec.Description)
	}
	if spec.Version != "1.0.0" {
		t.Errorf("expected version %q, got %q", "1.0.0", spec.Version)
	}
}

func TestParseJSON_Invalid(t *testing.T) {
	_, err := parser.ParseJSON([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestParseYAML(t *testing.T) {
	input := []byte("title: My Spec\ndescription: A YAML spec\nversion: 2.0.0\n")
	spec, err := parser.ParseYAML(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.Title != "My Spec" {
		t.Errorf("expected title %q, got %q", "My Spec", spec.Title)
	}
	if spec.Description != "A YAML spec" {
		t.Errorf("expected description %q, got %q", "A YAML spec", spec.Description)
	}
	if spec.Version != "2.0.0" {
		t.Errorf("expected version %q, got %q", "2.0.0", spec.Version)
	}
}

func TestParseYAML_Comments(t *testing.T) {
	input := []byte("# This is a comment\ntitle: Commented Spec\n")
	spec, err := parser.ParseYAML(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.Title != "Commented Spec" {
		t.Errorf("expected title %q, got %q", "Commented Spec", spec.Title)
	}
}
