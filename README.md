<p align="center">
  <img src="https://github.com/user-attachments/assets/b50dc84f-f418-4d58-9e1f-25f030c8509f" alt="Reqman cover" width="900">
</p>

# reqman

Reqman is a terminal-based HTTP client for managing and sending requests from files. It aims to be simple, fast, file based, and friendly to vim-style navigation.

## Status

This project is in the early stages of development. It is not feature-complete yet and may have bugs or missing functionality.

## Installation

### Homebrew (macOS and Linux)

```sh
brew install jzes/tap/reqman
```

The [official tap](https://github.com/jzes/homebrew-tap) installs release binaries
with SHA-256 verification. Go is not required. To update:

```sh
brew update
brew upgrade jzes/tap/reqman
```

### Ubuntu (.deb)

Download the `.deb` package from [GitHub Releases](https://github.com/jzes/reqman/releases/latest)
matching the architecture reported by `dpkg --print-architecture` (`amd64` or `arm64`).
From the download directory, install it with:

```sh
sudo apt install ./reqman_<version>_<architecture>.deb
```

Replace `<version>` and `<architecture>` with the values in the downloaded filename.
Go is not required. To update, download the newer package and run the same command.
These local packages do not configure an APT repository, so `apt upgrade` will not
download new reqman releases automatically. To uninstall:

```sh
sudo apt remove reqman
```

### Arch Linux (.pkg.tar.zst)

Download the `.pkg.tar.zst` package from [GitHub Releases](https://github.com/jzes/reqman/releases/latest)
matching your architecture (`x86_64` for standard Arch Linux, or `aarch64` for Arch Linux ARM).
From the download directory, install it with:

```sh
sudo pacman -U ./reqman-<version>-1-<architecture>.pkg.tar.zst
```

Replace `<version>` and `<architecture>` with the values in the downloaded filename.
Neither Go nor an AUR account is required. To update, download the newer package and
run the same command. These local packages do not configure a pacman repository,
so `pacman -Syu` will not download new reqman releases automatically. To uninstall:

```sh
sudo pacman -R reqman
```

### Release binaries and Go

Download the release archive for your platform from GitHub Releases, extract it, and move the `reqman` binary to a directory in your `PATH`.

Release artifacts are generated for:

- Linux x86_64 and ARM64
- macOS Intel and ARM64 (Apple Silicon / M1+)

You can also install from source with Go:

```sh
go install github.com/jzes/reqman@latest
```

Or run it directly from a cloned repository:

```sh
go run . [requests-dir]
```

## Usage

Reqman loads requests from the directory passed as the first argument. If no directory is provided, it loads requests from the current directory.

```sh
reqman ./requests
```

Only files with the `.curl` extension are loaded. Each file represents one request, and the file name is used as the request name in the TUI.

Basic flow:

1. Create one or more `.curl` files in a requests directory.
2. Start reqman with `reqman ./requests`.
3. Select a request from the left panel.
4. Edit the method, URL, headers, or body.
5. Run the request with the Do button or with `:r`.
6. Save changes with `:w`.

## Body editor

Reqman creates `~/.config/reqman/config.yaml` on first launch:

```yaml
editor-mode: in-line
```

The only configuration key is `editor-mode`:

- `in-line`: suspend reqman and run `$EDITOR` in the same terminal (default).
- `side-panel-tmux`: open `$EDITOR` in a tmux pane to the right.
- `side-panel-herdr`: open `$EDITOR` in a Herdr pane to the right.
- `gui`: run `$EDITOR` without controlling where its window opens.

The body panel is a read-only preview. Press `i` with it focused to edit in
`$EDITOR`. There is no built-in editor or automatic fallback. `$EDITOR`
may include quoted paths and arguments, for example `EDITOR='nvim'` or
`EDITOR='code --wait'`. GUI editors must wait until the file is closed (use
`--wait` for VS Code); otherwise reqman cannot know when editing is complete.
Side-panel modes require the corresponding multiplexer and CLI. An empty
`$EDITOR` displays an error only when editing is requested; loading, navigating,
sending, and saving requests do not require an editor.

Legacy `editor-mode: internal` configurations are treated as `in-line` without
rewriting the configuration file.

The body is copied to a private directory inside the system temporary directory,
using the request name with a `.json` extension for JSON content or `.txt`
otherwise. Save and close the editor to import the body as text into reqman;
no automatic JSON formatting or validation is performed. Editor or buffer-read
failures preserve the previous body. Temporary files are removed when the
editing session ends.
Use `:w` to persist the updated request to its `.curl` file.

## Response editor

Press `i` with the response panel focused to enter tab navigation (green border).
Use `h`/`l` or `Shift+Tab`/`Tab` to switch tabs, and `Esc` to return to panel
navigation. Press `i` again to open the selected tab's content
(Stats, Body, Headers, or Raw) in `$EDITOR`, without terminal borders, wrapping,
or truncation. The configured `editor-mode` is used.
GUI editors must wait until the buffer is closed.
The buffer accepts any text, and edits are discarded when the editor closes:
neither the request nor the response is changed. Temporary files are removed.
An empty `$EDITOR` or an editor failure displays an error without quitting.

Errors while saving, creating, loading, or editing requests are shown above the
response tabs without discarding the last HTTP result or changing the selected
tab. The message clears after a successful operation or a new request result.
Switching requests still clears the response; HTTP failures, cancellation, and
fatal errors retain their existing behavior.

## TUI Controls

Normal mode:

- `h`, `j`, `k`, `l`: move between panels or list items.
- `i`: edit the focused URL, headers, or body; enter tab navigation when response is focused, then press `i` again to open the selected tab in `$EDITOR`.
- `m`: open the method selector when the method panel is focused.
- `Enter` or `Space`: open the method selector when method is focused, or run the request when Do is focused.
- `a`: create a new request when the requests list is focused.
- `[` and `]`: switch response tabs when the response panel is focused.
- `:`: open the command prompt.
- `Esc`: leave insert mode, close selectors, or cancel an in-flight request.
- `Ctrl+C`: quit.

Command prompt:

- `:w`: save the current request.
- `:r`: run the current request.
- `:wr`: save and run the current request.
- `:wq`: save and quit.
- `:q`: quit.
- `:?`: open help.

## `.curl` Format

A request file must contain a shell-style `curl` command. Reqman parses the command and maps it to method, URL, headers, and body.

Supported fields:

- URL: the non-flag curl argument.
- Method: `-X`, `-XPOST`, `--request`, or `--request=POST`.
- Headers: `-H`, `-H'Name: Value'`, `--header`, or `--header='Name: Value'`.
- Body: `-d`, `--data`, `--data-raw`, `--data-binary`, `--data-ascii`, or `--json`.
- Redirect flag: `-L` or `--location` is accepted.

If a request has a body and no explicit method, Reqman uses `POST`. When sending a request, URLs without a scheme are sent with `http://` prepended.

When Reqman saves a request, it writes a single shell-quoted `curl` command and sorts headers before serializing.

## Examples

GET request:

```sh
curl -X GET -H 'Accept: application/json' https://api.example.com/books
```

POST request with JSON body:

```sh
curl -X POST -H 'Content-Type: application/json' -d '{"title":"Dune"}' https://api.example.com/books
```

Local request without scheme:

```sh
curl -X GET localhost:8080/health
```

## Known Limitations

- Reqman only loads `.curl` files.
- The `.curl` parser supports common curl flags, but it is not a full curl implementation.
- Unknown flags are ignored when possible.
- Environment variable expansion in `.curl` files is not supported.
- The app is still early-stage and may change between releases.

## Development

The HTTP model (`internal/domain/request.Request`) contains only method, URL,
headers, and body. A document (`internal/domain/document.Document`) associates
that request with its file path; the name is derived with `filepath.Base`.
An empty path denotes an unsaved document. File adapters load and save documents;
parsers, formatters, and the HTTP client work only with request content.
The file writer owns file-name normalization and destination selection. Saving
returns the document's effective path; the TUI updates its metadata only
after a successful write and retains that path for subsequent saves and reloads.
`WriteToFile(doc)` requires and preserves the document's existing path;
`WriteToNewFile(doc, newFileName)` selects a name in the configured directory.

Run all tests:

```sh
go test ./...
```

Run the app locally:

```sh
go run . [requests-dir]
```

## Releasing

Releases are created automatically when a semver tag is pushed:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The release workflow runs GoReleaser and uploads the generated archives and checksums to the GitHub release.

After publishing a stable release, update the version, URLs, and SHA-256 hashes
in `Formula/reqman.rb` in [jzes/homebrew-tap](https://github.com/jzes/homebrew-tap).
The tap is updated manually, following the same process as Morse.
