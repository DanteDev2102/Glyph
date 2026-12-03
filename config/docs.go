package config

const (
	RootSummary     string = "Start new projects from your own Git repository templates."
	RootDescription string = `
Glyph saves Git repositories as named templates and clones them to start
new projects, with a fresh Git history.

Typical workflow:
	glyph create --name api --repo https://github.com/MyUser/api-template.git
	glyph list
	glyph init api my-new-api

Templates are stored in ~/.config/Glyph/repositories.toml.
	`

	CreateUse         string = "create --name <template-name> --repo <repository-url> [flags]"
	CreateSummary     string = "Create a new template."
	CreateDescription string = `
Creates a new, user-defined command within Glyph that leverages remote Git repositories as scaffolding templates for project initialization.

This command allows you to define a new subcommand that, when invoked, will clone a specified Git repository. This cloned repository then serves as the foundation for creating new projects with a consistent and pre-configured structure.

You will need to provide the following information when creating a new command:

--name -n: The name of the new template. It must be unique and is used with the init command (e.g., glyph init <template-name> <destination>).
--repo -r: The URL of the Git repository containing the scaffolding template.
--branch -b (optional): The specific branch of the repository to clone. If not specified, the default branch will be used.
--tag -t (optional): A specific tag within the repository to checkout. Cannot be combined with --branch.
--summary -s (optional): A short, one-line description of the template.
--description -d (optional): A more detailed explanation of what this template provides.

The configuration for this new command will be stored in the ~/.config/Glyph/repositories.toml file, making it available for subsequent use with the init command.

Example:
	glyph create --name fiber-template --repo git@github.com:MyUser/fiber-template.git
	`

	InitUse         string = "init <template-name> <destination-directory>"
	InitSummary     string = "Initializes a new project using a custom template."
	InitDescription string = `
This command clones a pre-configured Git repository into the specified
destination directory, based on a template you've previously defined
using the 'create' command.

The template's Git history is not kept: after cloning, the .git directory
is removed and a new repository is initialized with 'git init'.

Arguments:
	<template-name>          The name of the custom template to use. Run
	                         'glyph list' to see the available names.

	<destination-directory>  The path where the project is created. It must
	                         not exist yet or must be an empty directory.

Flags:
	-b, --branch string  Clone this branch instead of the configured one.
	-t, --tag string     Clone this tag instead of the configured one.
	                     --branch and --tag cannot be used together.

Examples:
	glyph init node-basic my-new-app
	glyph init react-ui ~/Projects/frontend

Notes:
	Before using 'init', you must first define your custom templates using
	the 'create' command. Glyph reads the template configurations from
	~/.config/Glyph/repositories.toml.
	`

	RmUse         string = "rm <template-name>"
	RmSummary     string = "Delete a custom template."
	RmDescription string = `
Deletes a custom template configuration from Glyph.

This command removes the specified template entry from the
~/.config/Glyph/repositories.toml configuration file. Once deleted,
the template will no longer be available for use with the 'init' command.

<template-name> is the name of the custom template you wish to remove.

Examples:
	glyph rm my-old-template
	`

	SetUse         string = "set <old-template-name> [flags]"
	SetSummary     string = "Modify an existing custom template configuration."
	SetDescription string = `
Modifies an existing custom template configuration.

This command allows you to change the settings of a previously created
template in the ~/.config/Glyph/repositories.toml file. You can update
properties like the repository URL, branch, tag, summary, description,
and even rename the template.

<old-template-name> is the current name of the template you want to update.

Flags:
	-b, --branch string       The new branch for the template (removes its tag).
	-d, --description string  The new detailed description for the template.
	-n, --name string         The new name for the template (must not be in use).
	-r, --repo string         The new URL of the Git repository for the template.
	-s, --summary string      The new short description for the template.
	-t, --tag string          The new tag for the template (removes its branch).

Fields that are not passed keep their current value. --branch and --tag
cannot be used together.

Examples:
	glyph set existing-template --repo https://new-repo.com/project.git
	glyph set my-old-name --name my-new-name --summary "Updated description"
	`

	ListUse         string = "list"
	ListSummary     string = "List the configured templates."
	ListDescription string = `
Lists every custom template stored in ~/.config/Glyph/repositories.toml.

For each template it shows its name, the repository it clones, the branch
or tag it uses (if any) and its summary. The names shown are the ones to
use with the 'init' command.

Alias: ls

Examples:
	glyph list
	glyph ls
	`
)
