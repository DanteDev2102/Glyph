package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanteDev2102/Glyph/config"
	parser "github.com/DanteDev2102/Glyph/internal/parser"
	cli "github.com/spf13/cobra"
)

// Base is a struct that holds the configuration parser and the root command.
type Base struct {
	Conf *parser.Parser
	Root *cli.Command
}

// IBase defines the interface for initializing commands.
type IBase interface {
	InitCmd()
	CreateCmd()
	UpdateCmd()
	DeleteCmd()
	ListCmd()
}

var (
	repo        string
	branch      string
	tag         string
	summary     string
	name        string
	description string
)

// ConfigPath returns the location of the templates configuration file.
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}

	return filepath.Join(home, ".config", "Glyph", "repositories.toml"), nil
}

// New builds the CLI, loading templates from the configuration file. The file
// is created empty if it does not exist.
func New() (*Base, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	conf, err := parser.New(path)
	if err != nil {
		return nil, err
	}

	base := &Base{
		Conf: conf,
		Root: &cli.Command{
			Use:   "glyph",
			Short: config.RootSummary,
			Long:  config.RootDescription,
			CompletionOptions: cli.CompletionOptions{
				HiddenDefaultCmd: true,
			},
			// Errors are printed once by main; usage is only useful for flag errors.
			SilenceErrors: true,
			SilenceUsage:  true,
		},
	}

	base.Root.PersistentFlags().StringVarP(&name, "name", "n", "", "--name or -n [name template]")
	base.Root.PersistentFlags().StringVarP(&repo, "repo", "r", "", "--repo or -r [repository url]")
	base.Root.PersistentFlags().StringVarP(&branch, "branch", "b", "", "--branch or -b [branch]")
	base.Root.PersistentFlags().StringVarP(&tag, "tag", "t", "", "--tag or -t [tag]")
	base.Root.PersistentFlags().StringVarP(&summary, "summary", "s", "", "--summary or -s [summary]")
	base.Root.PersistentFlags().StringVarP(&description, "description", "d", "", "--description or -d [description]")

	base.CreateCmd()
	base.InitCmd()
	base.UpdateCmd()
	base.DeleteCmd()
	base.ListCmd()

	return base, nil
}
