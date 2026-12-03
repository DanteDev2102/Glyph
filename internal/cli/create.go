package cli

import (
	"github.com/DanteDev2102/Glyph/config"
	"github.com/DanteDev2102/Glyph/internal/parser"
	"github.com/spf13/cobra"
)

// CreateCmd adds the "create" command to the CLI root command.
func (cli *Base) CreateCmd() {
	cli.Root.AddCommand(&cobra.Command{
		Use:   config.CreateUse,
		Short: config.CreateSummary,
		Long:  config.CreateDescription,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cli.Conf.Write(&parser.Template{
				Name:        name,
				Summary:     summary,
				Description: description,
				Branch:      branch,
				Tag:         tag,
				Repo:        repo,
			})
		},
	})
}
