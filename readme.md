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

- [Installation](#installation)
  - [Ubuntu, Debian](#installation--ubuntu-debian)
  - [Fedora, RHEL](#installation--fedora-rhel)
  - [openSUSE](#installation--opensuse)
  - [Arch Linux](#installation--arch-linux)
  - [Nix](#installation--nix)
  - [Bash script](#installation--bash-script)
  - [From source](#installation--from-source)
- [Editor setup](#editor-setup)
  - [Neovim](#editor-setup--neovim)
  - [Other editors](#editor-setup--other-editors)
- [Rutina files](#rutina-files)
  - [Your first app](#rutina-files--your-first-app)
  - [Full layout](#rutina-files--full-layout)
- [Path scopes](#path-scopes)
- [Actions](#actions)
  - [compute](#actions--compute)
  - [defer](#actions--defer)
  - [edit](#actions--edit)
  - [ensure_absent](#actions--ensure-absent)
  - [ensure_dir](#actions--ensure-dir)
  - [ensure_file](#actions--ensure-file)
  - [ensure_fragment](#actions--ensure-fragment)
  - [ensure_link](#actions--ensure-link)
  - [exists](#actions--exists)
  - [exit](#actions--exit)
  - [fail](#actions--fail)
  - [glob](#actions--glob)
  - [http_request](#actions--http-request)
  - [print](#actions--print)
  - [prompt](#actions--prompt)
  - [read_file](#actions--read-file)
  - [return](#actions--return)
  - [routines.\<name\>](#actions--routinesname)
  - [script](#actions--script)
  - [sleep](#actions--sleep)
  - [steps](#actions--steps)
  - [switch](#actions--switch)
  - [sync](#actions--sync)
  - [truncate_file](#actions--truncate-file)
  - [value](#actions--value)
- [Expressions](#expressions)
  - [Basics](#expressions--basics)
  - [Additional functions](#expressions--additional-functions)
    - [log](#expressions--additional-functions--log)
    - [logJSON](#expressions--additional-functions--logjson)
    - [env](#expressions--additional-functions--env)
    - [envFallback](#expressions--additional-functions--envfallback)
    - [macro](#expressions--additional-functions--macro)
    - [fields](#expressions--additional-functions--fields)
    - [lines](#expressions--additional-functions--lines)
    - [camel](#expressions--additional-functions--camel)
    - [kebab](#expressions--additional-functions--kebab)
    - [pascal](#expressions--additional-functions--pascal)
    - [snake](#expressions--additional-functions--snake)
    - [basename](#expressions--additional-functions--basename)
    - [dirname](#expressions--additional-functions--dirname)
    - [extname](#expressions--additional-functions--extname)
    - [matchesGlob](#expressions--additional-functions--matchesglob)
    - [escapeGlob](#expressions--additional-functions--escapeglob)
    - [normalize](#expressions--additional-functions--normalize)
    - [md5Sum](#expressions--additional-functions--mdsum)
    - [sha1Sum](#expressions--additional-functions--shasum)
    - [sha256Sum](#expressions--additional-functions--shasum)
    - [sha512Sum](#expressions--additional-functions--shasum)
- [Environment variables](#environment-variables)
- [CLI Reference](#cli-reference)
  - [rutina add](#cli-reference--rutina-add)
  - [rutina check](#cli-reference--rutina-check)
  - [rutina list](#cli-reference--rutina-list)
  - [rutina lsp](#cli-reference--rutina-lsp)
  - [rutina man](#cli-reference--rutina-man)
  - [rutina run](#cli-reference--rutina-run)
- [Credits](#credits)
- [License](#license)

<a id="installation"></a>
## Installation

<a id="installation--ubuntu-debian"></a>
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

<a id="installation--fedora-rhel"></a>
### Fedora, RHEL

- Including: CentOS Stream, Rocky Linux, AlmaLinux
- Excluding: Bazzite, Silverblue, Kinoite etc.; see "Bash script" below

```bash
# Add the Rutina RPM repository
sudo curl -fsSL https://getrutina.vercel.app/rpm/rutina.repo -o /etc/yum.repos.d/rutina.repo

# Install
sudo dnf install rutina
```

<a id="installation--opensuse"></a>
### openSUSE

```bash
# Add the Rutina RPM repository
sudo zypper addrepo https://getrutina.vercel.app/rpm/rutina.repo

# Refresh repositories and install
sudo zypper refresh
sudo zypper install rutina
```

<a id="installation--arch-linux"></a>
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

<a id="installation--nix"></a>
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

<a id="installation--bash-script"></a>
### Bash script

- Can be handy in simple scenarios and on platforms such as macOS, Bazzite,
  Silverblue, Kinoite, SteamOS.
- However, consider one of the package or tool managers mentioned above.

```bash
curl -fsSL https://getrutina.vercel.app/install.sh | SHELL="$0" bash
```

<a id="installation--from-source"></a>
### From source

If you have Go installed, simply run:

```bash
go install github.com/gorutina/rutina@latest
```

<a id="editor-setup"></a>
## Editor setup

<a id="editor-setup--neovim"></a>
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

<a id="editor-setup--other-editors"></a>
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

<a id="rutina-files"></a>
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

<a id="rutina-files--your-first-app"></a>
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
      - print: "Hi ${{ PERSON_NAME ?? 'there' }}!"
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

<a id="rutina-files--full-layout"></a>
### Full layout

See [examples/full/rutina.yaml](examples/full/rutina.yaml).

<a id="path-scopes"></a>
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

<a id="actions"></a>
## Actions

<a id="actions--compute"></a>
### compute

Atom compute evaluates an expression to access or compute data dynamically.

See the language definition of Expr: [https://expr-lang.org/docs/language-definition](https://expr-lang.org/docs/language-definition)

```yaml
- compute: "1 + 1"
- print: "Result: ${{ it }}" # Result: 2
```

<a id="actions--defer"></a>
### defer

Construct defer pushes a new entry onto the defer stack. All defer entries are executed in Last In First Out order, immediately before the routine ends. This is useful for ensuring that certain stuff is always done, even when the routine has returned early.

```yaml
- defer:
    - print: "This will print second."
- defer:
    - print: "This will print first."

- if: "1 + 1 != 2"
  steps:
    - print: "Arithmetic error"
    - return:
      # We reached the end, but this will always be printed:
      # This will print first.
      # This will print second.

- print: "Arithemtic still works!"
# We reached the end, but this will always be printed:
# This will print first.
# This will print second.
```

<a id="actions--edit"></a>
### edit

Atom edit opens text in the editor specified by the "EDITOR" environment variable. If this variable is not set, nano is used. The text is stored in a temporary file. After editing, the atom returns the updated text and deletes the file.

```yaml
# Default editor specified by EDITOR environment variable will open...
- var: BakeryGoods
  edit:
    text: |
      * 4 pretzels
      * 1 loaf of bread
      * 2 cinnamon rolls
    ext: md # Markdown (default)

- print: "${{ vars.BakeryGoods }}" # Prints changes to the list above
```

<a id="actions--ensure-absent"></a>
### ensure_absent

Atom ensure\_absent removes a file or directory.

Without "exact", "path" is a doublestar glob. A match is removed when "filter" is true; "filter" sees "path" and "isDir". "exact" and "filter" exclude each other. With "exact", the path itself is removed.

```yaml
- ensure_absent: "entry::tmp/cache.txt"
- ensure_absent:
    path: "entry::**/*.log"
    filter: "not isDir"
```

<a id="actions--ensure-dir"></a>
### ensure_dir

Atom ensure\_dir creates a directory, including missing parents.

If the path already exists and is a directory, the atom does nothing. If it exists and is not a directory, the atom fails.

```yaml
- ensure_dir: "entry::build/out"
```

<a id="actions--ensure-file"></a>
### ensure_file

Atom ensure\_file creates an empty file, including missing parent directories.

If the path already exists, the atom does nothing.

```yaml
- ensure_file: "entry::config/local.yaml"
```

<a id="actions--ensure-fragment"></a>
### ensure_fragment

Atom ensure\_fragment replaces text matched by a regular expression.

"pattern" is compiled as a Go regexp. "value" is the replacement; "groups" holds the full match and the capturing groups. "pick" selects "first", "last", or "all" matches; "last" is the default. Unless "inline" is true, the whole line of a match is replaced, and a trailing newline is added to "value" when it has none.

If nothing matches, "fallback\_position" decides where "value" is inserted: "bof", "eof", "before\_fallback\_pattern", or "after\_fallback\_pattern". The last two use "fallback\_pattern" and "fallback\_pick". If that pattern is also missing, "value" is appended. The file is written only when its content changes.

```yaml
- ensure_fragment:
    path: "entry::config.txt"
    pattern: "^version:.*"
    value: "version: 2"
    pick: first
    fallback_position: eof
```

<a id="actions--ensure-link"></a>
### ensure_link

Atom ensure\_link creates a symbolic link at path pointing to to.

Missing parent directories are created. An existing symbolic link is replaced. If "path" exists and is not a symbolic link, the atom fails unless "force" is true.

```yaml
- ensure_link:
    path: "entry::bin/tool"
    to: "../lib/tool"
- ensure_link:
    path: "entry::current"
    to: "releases/1.2"
    force: true
```

<a id="actions--exists"></a>
### exists

Atom exists checks whether the file or directory exists.

```yaml
- exists: "entry::file.txt"
- print: "The file does exist."
  if: "it"
  else:
    - print: "Oops, the file is missing."
```

<a id="actions--exit"></a>
### exit

Atom exit stops execution at this point with the provided status code. Using "exit" will prevent any steps inside "defer" from being run.

```yaml
- routines.routine-which-may-fail: {}
  rescue:
    - print: "Oops: ${{ err.message }}"
    - exit: 1
```

<a id="actions--fail"></a>
### fail

Atom fail raises an error with the provided message, which can only be handled via the "rescue" option. Otherwise, it causes the app to exit (abnormally).

```yaml
- fail: "Impossible, arithmetic rules apply."
  if: "1 + 1 != 2"
```

<a id="actions--glob"></a>
### glob

Atom glob returns paths matching a doublestar pattern.

"filter" keeps a match when it is true and sees "path" and "isDir". Without a filter, every match is returned.

```yaml
- glob: "entry::**/*.go"
- print: "${{ it }}"
```

<a id="actions--http-request"></a>
### http_request

Atom http\_request sends an HTTP request and blocks until a response is available.

```yaml
- http_request:
    url: "https://backend.radiolise.com/api/v1/metadata"
    method: POST
    # "query" could also be "json". Or "body" for raw request bodies.
    query:
      url: "https://liveradio.swr.de/sw282p3/swr3/play.mp3"
    headers:
      X-My-Header: "my custom value"
    rescue:
      - print: "Unable to get any response: ${{ err.message }}"
      - return:

- steps:
    - compute: "it.json()"
    - print: |-
        Radio station is playing: ${{ it.title }}
        URL: ${{ it.url }}
  if: "it.ok"
  else:
    - print: |-
        Able to get a response, but server reported an error.
        Status: ${{ it.status }}
        Detail: ${{ it.tryJSON()?.detail }}
```

<a id="actions--print"></a>
### print

Atom print outputs text to the command line. Supports rendering with breakdown into segments and children. At the root level or in conjunction with the "content" property, the style that applies to the segment can be customized.

```yaml
- print: "Simple message"

- print:
    content: "Success message"
    style:
      foreground: "green"

- print:
    - content: "Success message\n"
      style:
        foreground: "green"
    - content:
        - "Some text with the word "
        - content: "red"
          style:
            bold: true
            foreground: "red"
        - " in it"
```

<a id="actions--prompt"></a>
### prompt

Atom prompt shows an interactive prompt to the user.

```yaml
- var: MayContinue
  prompt:
    type: confirm
    message: "Do you want to continue?"
```

```yaml
- var: Name
  prompt:
    type: input
    message: "What is your name?"
    placeholder: "John Doe"
```

```yaml
- var: Food
  prompt:
    type: multi_select
    message: "Which of these foods do you like?"
    options:
      - "Pizza"
      - "Fries"
      - "Falafel"
      - "Sushi"
```

```yaml
- var: Season
  prompt:
    type: select
    message: "What is your favorite season?"
    options:
      - "Spring"
      - "Summer"
      - "Fall"
      - "Winter"
```

```yaml
- var: EditedText
  prompt:
    type: text
    message: "You may edit this text to your liking."
    default: |-
      This is a
      multi-line example
      that can be edited.
```

<a id="actions--read-file"></a>
### read_file

Atom read\_file reads the content of a file and returns it as a string.

```yaml
# Assuming there is a file answer.txt with text "42":
- read_file: "entry::answer.txt"
- print: "Content: ${{ it }}" # Prints: Content: 42
```

<a id="actions--return"></a>
### return

Atom return returns a value to the caller and ends the current routine (which causes all "defer" constructs to be executed). If the value doesn't matter, it can be omitted.

```yaml
- if: "1 + 1 != 2"
  steps:
    - print: "Arithmetic error"
    - return: false

- print: "Arithemtic still works!"
- return: true
```

<a id="actions--routinesname"></a>
### routines.\<name\>

Atom routines.\<name> calls another routine by \<name> and receives its return value upon completion.

```yaml
routines:
  pay:
    flags:
      currency: string
      amount: int
    steps:
      # ...
      - return: "Thank you, got ${{ flags.amount }} ${{ flags.currency }}."

  pay-10-euros:
    steps:
      - var: Message
        routines.pay:
          currency: EUR
          amount: 10
      - print: "${{ vars.Message }}"

  pay-1000-rupees:
    steps:
      - var: Message
        routines.pay:
          currency: INR
          amount: 1000
      - print: "${{ vars.Message }}"
```

<a id="actions--script"></a>
### script

Atom script runs the code as a shell script in a separate, Bash-like interpreter. The result variable can be written to by piping to "$RUTINA\_OUTPUT".

It is recommended to run only programs that all users are likely to have installed. Furthermore, it is not recommended to use a CLI program whose use case is already covered by a Rutina atom.

```yaml
- script:
    code: |-
      #!/usr/bin/sh
      git -P diff changed-file.txt > $RUTINA_OUTPUT
- sync:
    dest: "entry::diff.md"
    content: |-
      # Changes
      ```diff
      ${{ it }}
      ```
```

<a id="actions--sleep"></a>
### sleep

Atom sleep blocks until a specified period of time has elapsed.

A number is interpreted as the number of seconds; a string is interpreted as a Go duration string. The latter supports various notations. See the documentation of the time package: [time.ParseDuration](https://pkg.go.dev/time#ParseDuration)

```yaml
- print: "Prints immediately."
- sleep: 2
- print: "Prints two seconds later."
- sleep: 2m30
- print: "Prints 2:30 min after the previous message."
```

<a id="actions--steps"></a>
### steps

Construct steps performs several actions in sequence and passes the result of the previous action to the next action via the "it" variable.

```yaml
- steps:
    - print: "Hello!"
    # Assuming there is a file answer.txt with text "42":
    - read_file: "answer.txt"
    - print: "Content: ${{ it }}" # Prints: Content: 42
    - print: "Done."
```

<a id="actions--switch"></a>
### switch

Construct switch performs exactly one of the actions, but adds the "case" property to all choices. If the current "case" condition is not met, Rutina selects the next action. If none of the conditions are met, "default" is selected.

```yaml
- var: UserChoice
  prompt:
    type: select
    message: "What country or group of countries do you want to visit next?"
    options:
      - "France"
      - "Mexico"
      - "Germany"
      - "The Anglosphere"

- switch:
    choices:
      - case: "vars.UserChoice == 'France'"
        print: "Bien-sûr !"

      - case: "vars.UserChoice == 'Mexico'"
        print: "¡Por supuesto!"

      - case: "vars.UserChoice == 'Germany'"
        print: "Natürlich!"

    default:
      - print: "Of course!"
```

<a id="actions--sync"></a>
### sync

Atom sync copies a file or directory to "dest", or writes "content" there.

"content" and "src" exclude each other. A trailing slash on a file source is an error. A trailing slash on "dest", or a dest that is already a directory, places a file under that directory using the source base name. A directory source without a trailing slash is copied as a subdirectory of "dest"; with a trailing slash, its contents are copied into "dest".

"filter" applies to files and sees "path". "on\_conflict" is a list of strategy and an optional "if"; the first matching strategy is used. Strategies are "fail", "skip", and "replace". "fail" is the default. "templating" renders copied files as Go templates when enabled.

```yaml
- sync:
    dest: "entry::README.md"
    content: |-
      # Hello
- sync:
    src: "entry::templates/"
    dest: "entry::out/"
    templating: true
```

<a id="actions--truncate-file"></a>
### truncate_file

Atom truncate\_file removes the contents of an existing file.

```yaml
- truncate_file: "entry::logs/app.log"
```

<a id="actions--value"></a>
### value

Atom value decodes any YAML value. Placeholders are evaluated using Expr. Unlike "compute", this atom allows mixing with static values. However, expressions must always be specified within placeholders.

See the language definition of Expr: [https://expr-lang.org/docs/language-definition](https://expr-lang.org/docs/language-definition)

```yaml
- value:
    FirstName: "John"
    LastName: "Doe"
    UserID: "${{ vars.NextID }}"
- print: |-
    Name: ${{ it.FirstName }} ${{ it.LastName }}
    ID:   ${{ it.UserID }}
```

<a id="expressions"></a>
## Expressions

<a id="expressions--basics"></a>
### Basics

Expressions are based on Expr, so make sure you're familiar with its language
definition: <https://expr-lang.org/docs/language-definition>

<a id="expressions--additional-functions"></a>
### Additional functions

Besides [Expr](https://expr-lang.org/docs/language-definition)'s built-in
functions, those mentioned in this chapter are also supported.

<a id="expressions--additional-functions--log"></a>
#### log

Function log prints a value to stderr and returns it unchanged.

The printed form is the same one used by the print action.

<a id="expressions--additional-functions--logjson"></a>
#### logJSON

Function logJSON prints a value to stderr as indented JSON and returns it unchanged.

<a id="expressions--additional-functions--env"></a>
#### env

Function env returns the value of an environment variable, or an empty string when it is unset.

<a id="expressions--additional-functions--envfallback"></a>
#### envFallback

Function envFallback returns the value of an environment variable.

When the variable is unset, the second argument is returned instead. An empty but set variable is not replaced.

<a id="expressions--additional-functions--macro"></a>
#### macro

Function macro calls a named macro and returns its result.

Arguments after the name are passed to the macro. An unknown name is an error.

<a id="expressions--additional-functions--fields"></a>
#### fields

Function fields splits a string around whitespace, as [strings.Fields](https://pkg.go.dev/strings#Fields) does in Go.

<a id="expressions--additional-functions--lines"></a>
#### lines

Function lines splits a string into lines.

A trailing carriage return or line feed is removed from each line. A final empty line is kept when the string ends with a line break.

<a id="expressions--additional-functions--camel"></a>
#### camel

Function camel converts a string to lowerCamelCase.

<a id="expressions--additional-functions--kebab"></a>
#### kebab

Function kebab converts a string to kebab-case.

<a id="expressions--additional-functions--pascal"></a>
#### pascal

Function pascal converts a string to PascalCase.

<a id="expressions--additional-functions--snake"></a>
#### snake

Function snake converts a string to snake\_case.

<a id="expressions--additional-functions--basename"></a>
#### basename

Function basename returns the last element of a path.

<a id="expressions--additional-functions--dirname"></a>
#### dirname

Function dirname returns a path without its last element.

<a id="expressions--additional-functions--extname"></a>
#### extname

Function extname returns the file extension, including the leading dot.

<a id="expressions--additional-functions--matchesglob"></a>
#### matchesGlob

Function matchesGlob reports whether a name matches a doublestar pattern.

The name is the first argument and the pattern is the second. \*\* crosses directories; an invalid pattern is an error.

<a id="expressions--additional-functions--escapeglob"></a>
#### escapeGlob

Function escapeGlob escapes glob metacharacters in a string.

\*, ?, \\, \[, ], { and } are prefixed with a backslash so the result can be matched literally.

<a id="expressions--additional-functions--normalize"></a>
#### normalize

Function normalize cleans a path, as [path.Clean](https://pkg.go.dev/path#Clean) does in Go.

. and .. elements are removed and repeated separators are collapsed. The result uses forward slashes.

<a id="expressions--additional-functions--mdsum"></a>
#### md5Sum

Function md5Sum returns the MD5 checksum of a string as lowercase hex.

<a id="expressions--additional-functions--shasum"></a>
#### sha1Sum

Function sha1Sum returns the SHA-1 checksum of a string as lowercase hex.

<a id="expressions--additional-functions--shasum"></a>
#### sha256Sum

Function sha256Sum returns the SHA-256 checksum of a string as lowercase hex.

<a id="expressions--additional-functions--shasum"></a>
#### sha512Sum

Function sha512Sum returns the SHA-512 checksum of a string as lowercase hex.

<a id="environment-variables"></a>
## Environment variables

| Name                            | Description                                                                                                |
|---------------------------------|------------------------------------------------------------------------------------------------------------|
| `RUTINA_LAYER` = `<names>`      | Comma-separated list of layers to enable. To learn more about layering, see [Rutina files](#rutina-files). |
| `RUTINA_VAR_<name>` = `<value>` | This will override or set global variable values in Rutina files.                                          |

<a id="cli-reference"></a>
## CLI Reference

Rutina: Automate tasks and build interactive CLIs.

Use: `rutina`

<a id="cli-reference--rutina-add"></a>
### rutina add

Writes a new YAML file in the current directory.

Without a name, the file is rutina.yaml. A name is written as rutina.<name>.yaml.
The file can set a layer and includes a commented routine example. An existing file is left untouched.

Use: `rutina add [name] [flags]`

Local flags:

```
  -b, --bare           omit the commented routine example
  -l, --layer string   set the layer field in the new file
  -c, --stdout         print the file instead of writing it
```

<a id="cli-reference--rutina-check"></a>
### rutina check

Loads the Rutina files in the current directory and reports the first error.

YAML problems are printed with their diagnostics. A clean configuration exits without output.

Use: `rutina check`

<a id="cli-reference--rutina-list"></a>
### rutina list

Prints routine names from the current directory, one per line, in sorted order.

Startup and YAML errors are reported the same way as with check.

Use: `rutina list`

<a id="cli-reference--rutina-lsp"></a>
### rutina lsp

Serves the Rutina language server on stdin and stdout.

Editors use it for diagnostics, hover, and completion. The process keeps running until the client closes the connection.

Use: `rutina lsp`

<a id="cli-reference--rutina-man"></a>
### rutina man

Writes a groff man page for rutina and its subcommands to stdout.

The page is section 1 and includes the descriptions and flags known at startup.

Use: `rutina man`

<a id="cli-reference--rutina-run"></a>
### rutina run

Runs a routine from the current directory.

Pass the routine name to run it directly and supply its flags. Without a name, an interactive list asks which routine to run. That list does not pass flags.

Use: `rutina run [routine]`

<a id="credits"></a>
## Credits

- [ArtCraft Services](https://github.com/storytold/artcraft-services): I studied
  the code they use to host their Linux repositories and implemented a
  similar, more lightweight solution in Go.

<a id="license"></a>
## License

[Mozilla Public License v2.0](LICENSE)
