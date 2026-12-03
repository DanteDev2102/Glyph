package parser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrBranchAndTag is returned when both a branch and a tag are given for the same template.
var ErrBranchAndTag = errors.New("use only --branch or only --tag, not both")

// Parser is a struct that holds the configuration file path and its parsed commands.
type Parser struct {
	File     string
	Commands []Command
}

// Command represents a parsed command with its associated metadata.
type Command struct {
	Repo   string
	Key    string
	Short  string
	Long   string
	Branch string
	Tag    string
}

// New returns a Parser for the given configuration file. The file (and its
// parent directory) is created empty if it does not exist yet.
func New(file string) (*Parser, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, fmt.Errorf("creating config directory: %w", err)
	}

	f, err := os.OpenFile(file, os.O_RDONLY|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("opening config file: %w", err)
	}
	f.Close()

	p := &Parser{File: file}
	if err := p.Refresh(); err != nil {
		return nil, err
	}

	return p, nil
}
