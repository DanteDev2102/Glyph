# List Command

The `list` command shows every custom template stored in the `~/.config/Glyph/repositories.toml` file, so you can see which names are available for `glyph init`.

**Usage:**

```sh
glyph list
```

`glyph ls` is an alias.

**Output:**

For each template, sorted by name, it prints:

- `NAME`: the template name, used as `glyph init <name> <destination>`.
- `REPOSITORY`: the Git repository the template clones.
- `REF`: the branch or tag that is cloned, or `-` for the repository's default branch.
- `SUMMARY`: the short description, or `-` if there is none.

**Example:**

```sh
glyph list
```

```text
NAME        REPOSITORY                                      REF              SUMMARY
api         https://github.com/me/api.git                   branch: develop  -
node-basic  https://github.com/expressjs/express-generator  -                Basic Express.js application
vue-legacy  https://github.com/vuejs/vue-cli                tag: v3.0.0      Vue CLI v3.0.0 template
```

If no templates are configured yet, it prints a hint on how to add one with `glyph create`.
