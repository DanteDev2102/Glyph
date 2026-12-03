package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/DanteDev2102/Glyph/internal/parser"
)

func TestPrintTemplates(t *testing.T) {
	var out bytes.Buffer

	err := printTemplates(&out, []parser.Command{
		{Key: "api", Repo: "https://example.com/api.git", Branch: "develop", Short: "Go API"},
		{Key: "web", Repo: "https://example.com/web.git", Tag: "v1.0.0"},
		{Key: "cli", Repo: "https://example.com/cli.git"},
	})
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4:\n%s", len(lines), out.String())
	}

	want := [][]string{
		{"NAME", "REPOSITORY", "REF", "SUMMARY"},
		{"api", "https://example.com/api.git", "branch:", "develop", "Go", "API"},
		{"web", "https://example.com/web.git", "tag:", "v1.0.0", "-"},
		{"cli", "https://example.com/cli.git", "-", "-"},
	}

	for i, fields := range want {
		if got := strings.Fields(lines[i]); strings.Join(got, " ") != strings.Join(fields, " ") {
			t.Errorf("line %d = %q, want fields %q", i, lines[i], fields)
		}
	}

	// Columns must be aligned: REPOSITORY starts at the same offset on every line.
	col := strings.Index(lines[0], "REPOSITORY")
	for _, line := range lines[1:] {
		if !strings.HasPrefix(line[col:], "https://") {
			t.Errorf("misaligned line: %q", line)
		}
	}
}

func TestPrintTemplatesEmpty(t *testing.T) {
	var out bytes.Buffer

	if err := printTemplates(&out, nil); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "glyph create") {
		t.Fatalf("empty output should hint at glyph create, got %q", out.String())
	}
}
