package parser

import (
	"fmt"
	"os"
	"sort"

	"github.com/pelletier/go-toml/v2"
)

func extractValue(data map[string]any, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}

	return ""
}

// Read loads and decodes the configuration file from disk.
func (p *Parser) Read() (map[string]any, error) {
	content, err := os.ReadFile(p.File)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.File, err)
	}

	config := map[string]any{}
	if err := toml.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", p.File, err)
	}

	return config, nil
}

// Refresh reloads the commands from the configuration file.
func (p *Parser) Refresh() error {
	data, err := p.Read()
	if err != nil {
		return err
	}

	commands := []Command{}
	for key, values := range data {
		section, ok := values.(map[string]any)
		if !ok {
			continue
		}

		commands = append(commands, Command{
			Key:    key,
			Repo:   extractValue(section, "repo"),
			Long:   extractValue(section, "description"),
			Short:  extractValue(section, "summary"),
			Branch: extractValue(section, "branch"),
			Tag:    extractValue(section, "tag"),
		})
	}

	sort.Slice(commands, func(i, j int) bool { return commands[i].Key < commands[j].Key })
	p.Commands = commands

	return nil
}
