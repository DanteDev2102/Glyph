# Glyph - Your CLI Code Template Accelerator

Glyph is a command-line template engine designed to **accelerate the start of your projects** by allowing you to **quickly clone predefined code structures**. It simplifies the bootstrapping process by offering an efficient way to access and replicate ready-made code templates.

**Tired of wasting time setting up projects from scratch?**

**Glyph offers you a solution to:**

- **Access your own code templates hosted in repositories (GitHub, GitLab, etc.).**
- **Specify the repository, optionally the branch or tag, and directory for your project.**
- **Clone the template structure directly into your local directory.**

**With Glyph, you can:**

- **Start new projects in seconds using your own structures.**
- **Maintain consistency across different projects by using the same foundations.**
- **Explore and utilize templates shared by the community or your team.**

### Installation Guide

**Clone the repository**

```sh
git clone https://github.com/DanteDev2102/Glyph.git ~/Glyph
```

**Compile this repository with go build**

Run the build and the installation script from the repository root, since the script copies `./glyph` and `./config/repositories.toml` from the current directory.

```sh
cd ~/Glyph
```

```sh
go build -o glyph ./cmd/app
```

**Execute the Installation Script**

**Mac / Linux**

```sh
sh ./install.sh
```

**Restart your terminal and YOU'RE READY TO USE GLYPH!**

**Documentation:**

- [**create**](/docs/create.md)

- [**init**](/docs/init.md)

- [**list**](/docs/list.md)

- [**rm**](/docs/rm.md)

- [**set**](/docs/set.md)
