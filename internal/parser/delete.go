package parser

import "fmt"

// DeleteSection removes a section from the configuration by its name.
func (p *Parser) DeleteSection(name string) error {
	config, err := p.Read()
	if err != nil {
		return err
	}

	if _, ok := config[name]; !ok {
		return fmt.Errorf("template %q does not exist", name)
	}

	delete(config, name)

	return p.save(config)
}
