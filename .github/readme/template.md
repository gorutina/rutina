{{ define "command" -}}
{{ if not .Cmd.Hidden -}}
{{ if gt .Level 2 }}{{ repeat "#" .Level }} {{ .Use }}

{{ end -}}
{{ if ne .Cmd.Long "" -}}
{{ .Cmd.Long }}

{{ else if ne .Cmd.Short "" -}}
{{ .Cmd.Short }}

{{ else -}}
{{ end -}}
Use: `{{ .Cmd.UseLine }}`

{{ if .Cmd.HasAvailableLocalFlags -}}
Local flags:

```
{{.Cmd.LocalFlags.FlagUsages -}}
```

{{ end -}}
{{ if ne .Use "rutina run" -}}
{{ $outer := . -}}
{{ range .Cmd.Commands -}}
{{ template "command" commandData $outer.Level $outer.Use . -}}
{{ end -}}
{{ end -}}
{{ end -}}
{{ end -}}

<div align="center">
  <h1>Rutina</h1>
  <p>🛠️ Automate tasks and build interactive CLIs.</p>
</div>

<br />

> [!WARNING]
> Rutina is experimental software. Breaking changes are to be expected with each
> update.

Rutina is a toolkit for automating tasks, managing code, and creating
interactive CLI experiences. It uses YAML actions so you can easily integrate it
with projects written in any language. You can even use it to run actions
on infrastructure level. See [Actions](#actions) below.

**Table of contents**:

<!-- TABLE OF CONTENTS -->

## Installation

### Ubuntu, Debian

- Including: Linux Mint, Pop!_OS, Elementary OS, Raspberry Pi OS

```bash
# Import the Rutina signing key (fingerprint 943BAC4C9A22F6CEF03A12519A5DC5D9E2A5E76F)
sudo install -d -m 755 /etc/apt/keyrings
sudo curl -fsSL https://getrutina.vercel.app/keys/rutina.gpg -o /etc/apt/keyrings/rutina.gpg
# apt's _apt user must be able to read the keyring, whatever the current umask
sudo chmod 644 /etc/apt/keyrings/rutina.gpg

# Add the Rutina repository source
sudo curl -fsSL https://getrutina.vercel.app/apt/rutina.sources -o /etc/apt/sources.list.d/rutina.sources

# Update package cache and install; apt now verifies the signed Release
sudo apt update
sudo apt install rutina
```

### Fedora, RHEL

- Including: CentOS Stream, Rocky Linux, AlmaLinux
- Excluding: Bazzite, Silverblue, Kinoite etc.; see "Bash script" below

```bash
# Add the Rutina RPM repository
sudo curl -fsSL https://getrutina.vercel.app/rpm/rutina.repo -o /etc/yum.repos.d/rutina.repo

# Install
sudo dnf install rutina
```

### openSUSE

```bash
# Add the Rutina RPM repository
sudo zypper addrepo https://getrutina.vercel.app/rpm/rutina.repo

# Refresh repositories and install
sudo zypper refresh
sudo zypper install rutina
```

### Arch Linux

- Including: Manjaro, EndeavourOS, CachyOS
- Excluding: SteamOS; see "Bash script" below

```bash
# Import the Rutina signing key and trust it locally (fingerprint 943BAC4C9A22F6CEF03A12519A5DC5D9E2A5E76F)
sudo pacman-key --init
sudo curl -fsSL https://getrutina.vercel.app/keys/rutina.asc -o /tmp/rutina.asc
sudo pacman-key --add /tmp/rutina.asc
sudo pacman-key --lsign-key 943BAC4C9A22F6CEF03A12519A5DC5D9E2A5E76F

# Download the Rutina repository configuration
sudo curl -fsSL https://getrutina.vercel.app/arch/rutina.conf -o /etc/pacman.d/rutina.conf

# Enable it in pacman.conf (safe to run more than once)
if ! grep -Fxq 'Include = /etc/pacman.d/rutina.conf' /etc/pacman.conf; then
  echo 'Include = /etc/pacman.d/rutina.conf' | sudo tee -a /etc/pacman.conf
fi

# Synchronize repositories and install; pacman now verifies the signed database
sudo pacman -Syu rutina
```

### Nix

With a Nix profile:

```bash
nix profile add github:gorutina/rutina
```

Alternatively, add this to your flake.nix:

```nix
inputs.rutina.url = "github:gorutina/rutina";
```

Followed by adding this to your packages:

```nix
inputs.rutina.packages.${system}.default
```

### Bash script

- Can be handy in simple scenarios and on platforms such as macOS, Bazzite,
  Silverblue, Kinoite, SteamOS.
- However, consider one of the package or tool managers mentioned above.

```bash
curl -fsSL https://getrutina.vercel.app/install.sh | SHELL="$0" bash
```

### From source

If you have Go installed, simply run:

```bash
go install github.com/gorutina/rutina@latest
```

## Editor setup

### Neovim

> [!IMPORTANT]
> Make sure rutina is in `PATH`. 

Add this to your init.lua:

```lua
vim.lsp.config("rutina", {
  cmd = { "rutina", "lsp" },
  filetypes = { "yaml" },
  root_dir = function(bufnr, on_dir)
    local name = vim.fn.fnamemodify(vim.api.nvim_buf_get_name(bufnr), ":t")
    if name == "rutina.yaml" or name:match("^rutina%..+%.yaml$") then
      on_dir(vim.fn.fnamemodify(vim.api.nvim_buf_get_name(bufnr), ":h"))
    end
  end,
})

vim.lsp.enable("rutina")
```

### Other editors

> [!NOTE]
> Dedicated JetBrains/IntelliJ plugin and VSCode extension planned!

Rutina's language features can be used in many editors that implement the
[Language Server Protocol (LSP)](https://en.wikipedia.org/wiki/Language_Server_Protocol).
A comprehensive list of supported editors and tools can be found here:
<https://microsoft.github.io/language-server-protocol/implementors/tools/>

Rutina's language server is opinionated: It does not offer any configurability
of its own, but leaves customization to the client. To start it, use the command
`rutina lsp`. Only stdio is supported for data transfer.

## Rutina files

To create a Rutina file, use the command [`rutina add`](#cli-reference--rutina-add).

Rutina files are named either `rutina.yaml` or `rutina.*.yaml`. Rutina merges
these files internally just as if everything was defined in a single file.

Files ending with `.local.yaml` have a higher priority and can be used to
override definitions on a single machine.

You may use the `layer` property to define a namespace for Rutina files that
belong together, meaning they are supposed to override ones without `layer`.
Layered files are disabled by default. To enable them, set the `RUTINA_LAYER`
environment variable to the layer. To load multiple layers, set its value to
a comma-separated list of names. Order matters (last definition wins).

### Your first app

> [!TIP]
> I would usually recommend to add a shell alias such as `alias rr='rutina run'`
> to save typing.

Create a new directory and run:

```bash
rutina add
```

Running `rutina add` without any flags or arguments will create this sample
file:

```yaml
routines:
#  greet:
#    steps:
#      - print: Hi from Rutina.
```

Next, uncomment this routine:

```yaml
routines:
  greet:
    steps:
      - print: Hi from Rutina.
```

And run it:

```bash
rutina run greet # Outputs "Hi from Rutina.".
rr greet # Provided you set up an alias and reloaded your shell config.
```

Let's add a meta property so we can override who we want to greet:

```yaml
PERSON_NAME: John Doe

routines:
  greet:
    steps:
      - print: "Hi {{ "${{ PERSON_NAME ?? 'there' }}" }}!"
```

This will print: "Hi John Doe!"

Create a new file:

```bash
rutina add male --layer male --bare
```

Move `PERSON_NAME` from `rutina.yaml` to `rutina.male.yaml`.

Now it will print: "Hi there!" - unless you explicitly run it with layer "male":

```bash
RUTINA_LAYER="male" rutina run greet
```

John Doe will be greeted again. Repeat the same thing with a "female" layer:

```bash
rutina add female --layer female --bare
```

This time, add `PERSON_NAME` and set it to Jane Doe. Running `greet` with
`RUTINA_LAYER="female"` will make your app greet her instead.

Rutina can be really powerful, and I may add more examples in the future. For
now, refer to the chapter [Actions](#actions) to see what is supported besides
`print`.

### Full layout

See [examples/full/rutina.yaml](examples/full/rutina.yaml).

## Path scopes

A path given to an action is an expression. After it is evaluated, an optional
prefix selects the directory the rest of the path is relative to. Without a
prefix, that directory is the entry directory.

| Prefix        | Directory                                                                                        |
|---------------|--------------------------------------------------------------------------------------------------|
| `entry::`     | Directory Rutina was started in.                                                                 |
| `self::`      | Directory of the namespace that defines the running routine. At the root this matches `entry::`. |
| `cwd::`       | Current working directory. The result must still lie inside the routine directory.               |
| `user_home::` | Home directory of the current user.                                                              |
| `fs_root::`   | Root of the filesystem.                                                                          |
| `temp::`      | Temporary directory created for this process the first time it is used.                          |

A path cannot escape the directory selected by its prefix. This means you should either use
absolute paths or put your entry `rutina.yaml` at the root of paths you want to access.

## Actions

{{ range .ActionDocPairs -}}
### {{ .Name }}

{{ .Doc }}
{{ end -}}

## Expressions

### Basics

Expressions are based on Expr, so make sure you're familiar with its language
definition: <https://expr-lang.org/docs/language-definition>

### Additional functions

Besides [Expr](https://expr-lang.org/docs/language-definition)'s built-in
functions, those mentioned in this chapter are also supported.

{{ range .FunctionDocPairs -}}
#### {{ .Name }}

{{ .Doc }}
{{ end -}}

## Environment variables

| Name                            | Description                                                                                                |
|---------------------------------|------------------------------------------------------------------------------------------------------------|
| `RUTINA_LAYER` = `<names>`      | Comma-separated list of layers to enable. To learn more about layering, see [Rutina files](#rutina-files). |
| `RUTINA_VAR_<name>` = `<value>` | This will override or set global variable values in Rutina files.                                          |

## CLI Reference

{{ template "command" commandData 1 "" .RootCommand -}}

## Credits

- [ArtCraft Services](https://github.com/storytold/artcraft-services): I studied
  the code they use to host their Linux repositories and implemented a
  similar, more lightweight solution in Go.

## License

[Mozilla Public License v2.0](LICENSE)
