package converter_test

import (
	"strings"
	"testing"

	"github.com/dungnguyen18-ntq/spec2md/internal/converter"
)

func TestConvert_JSON(t *testing.T) {
	input := []byte(`{"title":"My API","description":"An API description","version":"1.0.0"}`)
	md, err := converter.Convert(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "# My API") {
		t.Errorf("expected markdown to contain '# My API', got:\n%s", md)
	}
	if !strings.Contains(md, "**Version:** 1.0.0") {
		t.Errorf("expected markdown to contain version, got:\n%s", md)
	}
	if !strings.Contains(md, "An API description") {
		t.Errorf("expected markdown to contain description, got:\n%s", md)
	}
}

func TestConvert_YAML(t *testing.T) {
	input := []byte("title: My Spec\ndescription: A YAML spec\nversion: 2.0.0\n")
	md, err := converter.Convert(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "# My Spec") {
		t.Errorf("expected markdown to contain '# My Spec', got:\n%s", md)
	}
}

func TestConvert_EmptyTitle(t *testing.T) {
	input := []byte(`{}`)
	md, err := converter.Convert(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "# Specification") {
		t.Errorf("expected default title 'Specification', got:\n%s", md)
	}
}

func TestConvert_InvalidJSON(t *testing.T) {
	input := []byte(`{invalid}`)
	_, err := converter.Convert(input)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
