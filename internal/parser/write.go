package parser

import (
	"errors"
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Template represents the structure for storing template metadata.
type Template struct {
	Name        string
	Repo        string
	Description string
	Summary     string
	Branch      string
	Tag         string
}

// save encodes the configuration, writes it to disk and reloads the commands.
func (p *Parser) save(config map[string]any) error {
	data, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}

	if err := os.WriteFile(p.File, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", p.File, err)
	}

	return p.Refresh()
}

func setIfNotEmpty(section map[string]any, key, value string) {
	if value != "" {
		section[key] = value
	}
}

// Write adds a new template to the configuration.
func (p *Parser) Write(tmpl *Template) error {
	if tmpl.Name == "" || tmpl.Repo == "" {
		return errors.New("--name and --repo are required")
	}

	if tmpl.Branch != "" && tmpl.Tag != "" {
		return ErrBranchAndTag
	}

	config, err := p.Read()
	if err != nil {
		return err
	}

	if _, exists := config[tmpl.Name]; exists {
		return fmt.Errorf("template %q already exists", tmpl.Name)
	}

	section := map[string]any{"repo": tmpl.Repo}
	setIfNotEmpty(section, "branch", tmpl.Branch)
	setIfNotEmpty(section, "tag", tmpl.Tag)
	setIfNotEmpty(section, "summary", tmpl.Summary)
	setIfNotEmpty(section, "description", tmpl.Description)

	config[tmpl.Name] = section

	return p.save(config)
}

// WriteSection updates an existing template. Only the non-empty fields of tmpl
// are changed; every other field of the template is kept as it was. Setting a
// branch removes the template's tag and vice versa, since they are exclusive.
// A non-empty tmpl.Name renames the template.
func (p *Parser) WriteSection(tmpl *Template, name string) error {
	if tmpl.Branch != "" && tmpl.Tag != "" {
		return ErrBranchAndTag
	}

	config, err := p.Read()
	if err != nil {
		return err
	}

	section, ok := config[name].(map[string]any)
	if !ok {
		return fmt.Errorf("template %q does not exist", name)
	}

	updated := make(map[string]any, len(section))
	for key, value := range section {
		updated[key] = value
	}

	setIfNotEmpty(updated, "repo", tmpl.Repo)
	setIfNotEmpty(updated, "summary", tmpl.Summary)
	setIfNotEmpty(updated, "description", tmpl.Description)

	if tmpl.Branch != "" {
		updated["branch"] = tmpl.Branch
		delete(updated, "tag")
	}

	if tmpl.Tag != "" {
		updated["tag"] = tmpl.Tag
		delete(updated, "branch")
	}

	if tmpl.Name != "" && tmpl.Name != name {
		if _, exists := config[tmpl.Name]; exists {
			return fmt.Errorf("template %q already exists", tmpl.Name)
		}

		delete(config, name)
		name = tmpl.Name
	}

	config[name] = updated

	return p.save(config)
}
