# Init Command

The `init` command leverages the custom templates configured in the ~/.config/Glyph/repositories.toml file. For each defined template, a corresponding subcommand is dynamically created under init, allowing you to quickly clone and initialize new projects based on your custom scaffolding.

**Usage:**

```sh
glyph init <template_name> <destination_directory>
```

**Arguments:**

- `<template_name>`: The name of the custom template you want to use (as defined with the create command). Run `glyph list` to see the available names.
- `<destination_directory>`: The path where you want to clone the template repository and initialize your new project. It must not exist yet or must be an empty directory.

**Options:**

- `--branch`, `-b`: _(Optional)_ Clone this branch instead of the one configured for the template.
- `--tag`, `-t`: _(Optional)_ Clone this tag instead of the one configured for the template.

`--branch` and `--tag` cannot be used together. Without either, the template's configured tag or branch is used, the tag taking priority, or the repository's default branch if neither is set.

The template's Git history is not kept: after cloning, Glyph removes the `.git` directory and runs `git init`, so the project starts with a fresh repository.

**Examples:**

Initializing a new Node.js project using the node-basic template:

```sh
glyph init node-basic my-new-node-app
```

Initializing a React project using the react-ui template:

```sh
glyph init react-ui frontend
```
