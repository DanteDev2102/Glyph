package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newTestParser(t *testing.T, content string) *Parser {
	t.Helper()

	file := filepath.Join(t.TempDir(), "repositories.toml")
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := New(file)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func section(t *testing.T, p *Parser, name string) map[string]any {
	t.Helper()

	config, err := p.Read()
	if err != nil {
		t.Fatal(err)
	}

	s, ok := config[name].(map[string]any)
	if !ok {
		t.Fatalf("template %q not found in %v", name, config)
	}

	return s
}

func TestNewCreatesMissingFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nested", "Glyph", "repositories.toml")

	p, err := New(file)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := os.Stat(file); err != nil {
		t.Fatalf("config file was not created: %v", err)
	}

	if len(p.Commands) != 0 {
		t.Fatalf("Commands = %v, want empty", p.Commands)
	}
}

func TestNewInvalidTOML(t *testing.T) {
	file := filepath.Join(t.TempDir(), "repositories.toml")
	if err := os.WriteFile(file, []byte("[broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := New(file); err == nil {
		t.Fatal("New() error = nil, want parse error")
	}
}

func TestWriteEscapesValues(t *testing.T) {
	p := newTestParser(t, "")

	tmpl := &Template{
		Name:        "x",
		Repo:        "a\"\nevil = \"1",
		Description: `say "hi" \ bye`,
	}
	if err := p.Write(tmpl); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	s := section(t, p, "x")
	if s["repo"] != tmpl.Repo || s["description"] != tmpl.Description {
		t.Fatalf("values not preserved: %v", s)
	}

	if _, injected := s["evil"]; injected {
		t.Fatalf("injected key found: %v", s)
	}

	if len(p.Commands) != 1 || p.Commands[0].Repo != tmpl.Repo {
		t.Fatalf("Commands not refreshed: %v", p.Commands)
	}
}

func TestWriteValidation(t *testing.T) {
	p := newTestParser(t, "[existing]\nrepo = \"r\"\n")

	cases := map[string]*Template{
		"missing name":   {Repo: "r"},
		"missing repo":   {Name: "n"},
		"branch and tag": {Name: "n", Repo: "r", Branch: "b", Tag: "t"},
		"duplicate":      {Name: "existing", Repo: "r"},
	}

	for name, tmpl := range cases {
		t.Run(name, func(t *testing.T) {
			if err := p.Write(tmpl); err == nil {
				t.Fatal("Write() error = nil, want error")
			}
		})
	}
}

func TestWriteSectionKeepsUnchangedFields(t *testing.T) {
	p := newTestParser(t, `[example]
repo = "https://example.com/repo.git"
branch = "develop"
summary = "old summary"
description = "old description"
`)

	if err := p.WriteSection(&Template{Summary: "new summary"}, "example"); err != nil {
		t.Fatalf("WriteSection() error = %v", err)
	}

	s := section(t, p, "example")
	want := map[string]string{
		"repo":        "https://example.com/repo.git",
		"branch":      "develop",
		"summary":     "new summary",
		"description": "old description",
	}

	for key, value := range want {
		if s[key] != value {
			t.Errorf("%s = %v, want %q", key, s[key], value)
		}
	}
}

func TestWriteSectionBranchAndTagAreExclusive(t *testing.T) {
	p := newTestParser(t, "[example]\nrepo = \"r\"\nbranch = \"develop\"\n")

	if err := p.WriteSection(&Template{Tag: "v1.0.0"}, "example"); err != nil {
		t.Fatal(err)
	}

	s := section(t, p, "example")
	if s["tag"] != "v1.0.0" || s["branch"] != nil {
		t.Fatalf("after setting tag: %v", s)
	}

	if err := p.WriteSection(&Template{Branch: "main"}, "example"); err != nil {
		t.Fatal(err)
	}

	s = section(t, p, "example")
	if s["branch"] != "main" || s["tag"] != nil {
		t.Fatalf("after setting branch: %v", s)
	}

	err := p.WriteSection(&Template{Branch: "b", Tag: "t"}, "example")
	if !errors.Is(err, ErrBranchAndTag) {
		t.Fatalf("error = %v, want ErrBranchAndTag", err)
	}
}

func TestWriteSectionRename(t *testing.T) {
	p := newTestParser(t, "[old]\nrepo = \"r\"\nbranch = \"b\"\n\n[other]\nrepo = \"o\"\n")

	if err := p.WriteSection(&Template{Name: "other"}, "old"); err == nil {
		t.Fatal("renaming onto an existing template should fail")
	}

	if err := p.WriteSection(&Template{Name: "new"}, "old"); err != nil {
		t.Fatal(err)
	}

	config, err := p.Read()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := config["old"]; ok {
		t.Fatal("old template still present")
	}

	if s := section(t, p, "new"); s["repo"] != "r" || s["branch"] != "b" {
		t.Fatalf("renamed template lost fields: %v", s)
	}
}

func TestWriteSectionMissing(t *testing.T) {
	p := newTestParser(t, "")

	if err := p.WriteSection(&Template{Summary: "s"}, "nope"); err == nil {
		t.Fatal("WriteSection() error = nil, want error")
	}
}

func TestDeleteSection(t *testing.T) {
	p := newTestParser(t, "[a]\nrepo = \"r\"\n\n[b]\nrepo = \"r\"\n")

	if err := p.DeleteSection("a"); err != nil {
		t.Fatal(err)
	}

	if len(p.Commands) != 1 || p.Commands[0].Key != "b" {
		t.Fatalf("Commands = %v, want only b", p.Commands)
	}

	if err := p.DeleteSection("a"); err == nil {
		t.Fatal("deleting a missing template should fail")
	}
}
