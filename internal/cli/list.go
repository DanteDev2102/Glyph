package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/DanteDev2102/Glyph/config"
	"github.com/DanteDev2102/Glyph/internal/parser"
	"github.com/spf13/cobra"
)

// ref describes which git ref a template clones.
func ref(command parser.Command) string {
	switch {
	case command.Tag != "":
		return "tag: " + command.Tag
	case command.Branch != "":
		return "branch: " + command.Branch
	default:
		return "-"
	}
}

func orDash(value string) string {
	if value == "" {
		return "-"
	}

	return value
}

// printTemplates writes the templates as an aligned table.
func printTemplates(out io.Writer, commands []parser.Command) error {
	if len(commands) == 0 {
		_, err := fmt.Fprintln(out, "No templates configured yet. Add one with: glyph create --name <name> --repo <url>")
		return err
	}

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tREPOSITORY\tREF\tSUMMARY")

	for _, command := range commands {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", command.Key, orDash(command.Repo), ref(command), orDash(command.Short))
	}

	return w.Flush()
}

// ListCmd adds the "list" command to the CLI, showing every configured template.
func (cli *Base) ListCmd() {
	cli.Root.AddCommand(&cobra.Command{
		Use:     config.ListUse,
		Aliases: []string{"ls"},
		Short:   config.ListSummary,
		Long:    config.ListDescription,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return printTemplates(cmd.OutOrStdout(), cli.Conf.Commands)
		},
	})
}
