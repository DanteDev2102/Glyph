package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/DanteDev2102/Glyph/config"
	"github.com/DanteDev2102/Glyph/internal/parser"
	"github.com/spf13/cobra"
)

// checkDestination accepts a path that does not exist yet or is an empty directory.
func checkDestination(path string) error {
	entries, err := os.ReadDir(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("cannot use %q as destination: %w", path, err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("destination %q already exists and is not empty", path)
	}

	return nil
}

// runGit runs git with the given arguments and includes its output in the error on failure.
func runGit(args ...string) error {
	output, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s failed: %w\n%s", args[0], err, strings.TrimSpace(string(output)))
	}

	return nil
}

func chargeTemplates(initCmd *cobra.Command, commands []parser.Command) {
	for _, command := range commands {
		initCmd.AddCommand(&cobra.Command{
			Use:   fmt.Sprintf("%s <destination-directory>", command.Key),
			Short: command.Short,
			Long:  command.Long,
			Args:  cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				if branch != "" && tag != "" {
					return parser.ErrBranchAndTag
				}

				dest := strings.TrimSpace(args[0])
				if dest == "" {
					return errors.New("destination directory is required")
				}

				if err := checkDestination(dest); err != nil {
					return err
				}

				var detail string

				arg := []string{"clone", "--depth=1", command.Repo, dest}

				if tag != "" {
					detail = tag
				} else if branch != "" {
					detail = branch
				} else if command.Tag != "" {
					detail = command.Tag
				} else if command.Branch != "" {
					detail = command.Branch
				}

				if len(detail) > 0 {
					arg = append(arg, "-b", detail, "--single-branch")
				}

				if err := runGit(arg...); err != nil {
					return err
				}

				gitDir := filepath.Join(dest, ".git")
				if output, err := exec.Command("rm", "-rf", gitDir).CombinedOutput(); err != nil {
					return fmt.Errorf("removing %s failed: %w\n%s", gitDir, err, strings.TrimSpace(string(output)))
				}

				return runGit("init", dest)
			},
		})
	}
}

// InitCmd initializes the CLI with the "init" command.
func (cli *Base) InitCmd() {
	initCmd := &cobra.Command{
		Use:   config.InitUse,
		Short: config.InitSummary,
		Long:  config.InitDescription,
	}

	chargeTemplates(initCmd, cli.Conf.Commands)

	cli.Root.AddCommand(initCmd)
}
