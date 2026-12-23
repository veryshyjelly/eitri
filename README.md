# ⚒️ Eitri

**Pick a problem. Write your solution. Save to test.**

Eitri is a terminal companion for competitive programming. Send a problem from your browser, edit your solution in your preferred editor, and see sample-test results whenever you save. When you are ready, copy the prepared source for submission.

Your language, editor, and toolchain are configurable. Eitri runs the commands and follows the source-generation rules you provide; its bundled language starters are examples, not a fixed support list.

**[Get started](https://eitri.veryshyjelly.in/get-started/)** · [Website](https://eitri.veryshyjelly.in/) · [Documentation](https://eitri.veryshyjelly.in/handbook/) · [Releases](https://github.com/veryshyjelly/eitri/releases)

[![License: GPL-2.0](https://img.shields.io/badge/License-GPL--2.0-yellow.svg)](LICENSE)

[![Eitri showing sample-test results alongside Zed](use_with_zed.png)](https://eitri.veryshyjelly.in/#demo)

[Watch the browser → editor → test workflow](https://eitri.veryshyjelly.in/#demo).

## What Eitri handles

- **Receive problems and samples** through the [Competitive Companion](https://github.com/jmerle/competitive-companion) browser extension.
- **Prepare solution files** using your naming rules and starter templates, with optional editor launch.
- **Run samples on save**, showing input, expected output, actual output, and errors in the terminal.
- **Prepare submission source**, optionally combining selected snippets or copying a text artifact produced by your build.

Use a compiler, an interpreter, or a project build command. Keep source transformations and snippet linking optional. Your installed toolchain determines what runs locally; the online judge determines what it accepts.

## Install

### macOS and Linux · Homebrew

```sh
brew install veryshyjelly/tap/eitri
```

The formula is maintained in [veryshyjelly/homebrew-tap](https://github.com/veryshyjelly/homebrew-tap). 

### Windows · Scoop

```powershell
scoop bucket add eitri https://github.com/veryshyjelly/eitri.git
scoop install eitri/eitri
```

Windows x64 and ARM64 packages are available.

### With Go

Requires [Go](https://go.dev/dl/) **1.25.11 or newer**:

```sh
go install github.com/veryshyjelly/eitri@latest
```

You also need your language’s compiler or runtime. The browser workflow uses the Competitive Companion extension. The [first-run guide](https://eitri.veryshyjelly.in/get-started/) covers these prerequisites and provides a complete workspace and configuration.

## Try it without a browser

Use a build that lists `--init` and `--problem` in `eitri --help`. Older packages may not include them yet. In an empty directory, choose `cpp`, `python`, `rust` or `ocaml` and use your installed toolchain:

```sh
eitri --init python
eitri --problem problem.json --check
```

This creates `eitri.yml`, a blank base template, a working solution and three practice cases. Existing files are never replaced. Use `--root DIR` to initialize another existing directory; switch to it before checking. The starter routes Codeforces problemset and contest pages. For other judges, add filename rules.

Alternatively, with Go 1.25.11+ and Python 3 on `PATH`, try the checkout from the repository root:

```sh
go run . --root examples/watermelon --config examples/watermelon/eitri.yml --problem examples/watermelon/problem.json --check
```

Expect `AC` for three cases, including the easily missed weight `2`. Drop `--check` to open the [same problem](examples/watermelon/problem.json) in the terminal. Press `r` to run, or edit [4-A.py](examples/watermelon/4-A.py) and save. Try removing `weight >= 4 and` and press `d` to find the failure. On Windows, change `python3` in the example YAML to `python` if needed.

## Your first problem

1. Follow the [first-run guide](https://eitri.veryshyjelly.in/get-started/) to create a workspace and `eitri.yml` for your language and operating system.
2. Run `eitri` from that workspace and keep it open.
3. Open a supported problem page and click Competitive Companion to send the problem and samples to Eitri.
4. Edit the solution file. With `run_on_save` enabled, saving runs the samples; press `r` to run them manually.
5. Press `c` to copy the prepared solution, then paste it into the judge's submission page.

If the default workspace configuration is missing, the picker offers runnable workspaces and advanced YAML-only templates. For a custom config path only the YAML options appear. Edit advanced templates and create their referenced files before starting Eitri again. Automatic file creation and editor launch depend on your configuration.

For optional browser submission automation, see [cp-submit](https://github.com/veryshyjelly/cp-submit) for CSES, AtCoder, and Codeforces. Read the [integration notes](https://eitri.veryshyjelly.in/handbook/#submission) before enabling it, including compatibility limits and the manual fallback.

## Keep and replay a tricky case

Use `[` / `]` to revisit the last 20 incoming problems in arrival order, including contests. Switching keeps sample inputs and custom cases, cancels the old run, and prepares the selected file again. Results are deliberately not reused. Press `a` to add a case, then `s` to save the current set **before quitting**. The header shows the new path under `.eitri/` in the workspace. Repeat saves get numbered filenames, never overwrite previous snapshots, and are not automatic.

```sh
# From a configured workspace; substitute the filename shown after saving.
eitri --problem .eitri/4-A.py.json
eitri --problem .eitri/4-A.py.json --check --json
```

- `--problem FILE` reads one Competitive Companion JSON problem (up to 4 MiB). Neither offline mode binds a port. The TUI still honors `create_file`, `editor` and `run_on_save` and can copy to the clipboard. Browser submission needs live mode.
- `--check` judges the **existing** source once, without the picker, editor or watcher. Use `--problem -` for stdin. Only a successful, nonempty all-AC run exits 0. Interactive problems aren't judged. `--json` writes one object with `name`, `status`, ordered `cases` (one-based `case`, `status`, `seconds`, optional `memoryKiB` and `detail`) and optional `error`. Invalid input or setup can fail on stderr without a report.
- Snapshots contain problem metadata, inputs and expected outputs, not your program or its results. Keep the workspace config and source, and review URLs and cases before sharing. The URL must match a filename rule. `--problem` and `--config` paths are relative to the current directory, not `--root`.
- **Migration:** generated solution paths must stay inside `--root`. If a filename rule points elsewhere, choose the containing workspace with `--root` and adjust the rule and other relative paths. Avoid absolute or escaping symlinks in solution paths. Configured template and library inputs may still be absolute. Each sample needs string `input` and `output` fields; use `""` for an empty stream.

## Go deeper

| You want to… | Read |
| --- | --- |
| Complete your first sample test | [Get started](https://eitri.veryshyjelly.in/get-started/) |
| Use another language, runtime, or project build | [Languages & toolchains](https://eitri.veryshyjelly.in/setups/) |
| Understand file creation, source transformation, and snippet linking | [How Eitri works](https://eitri.veryshyjelly.in/handbook/) |
| Look up a YAML field, template value, or helper | [Configuration reference](https://eitri.veryshyjelly.in/reference/) |
| Diagnose intake, path, build, or submission problems | [Troubleshooting](https://eitri.veryshyjelly.in/handbook/#troubleshooting) |

## Terminal essentials

Run `eitri --help` for all options. Use `--config <file>` to select a configuration, `--root <dir>` to select the workspace, and `--vertical` for stacked panes. Selecting a config file does not change the workspace root.

| Key | Action |
| --- | --- |
| `r` | Run samples |
| `c` | Copy the prepared solution |
| `a` | Add a custom test case |
| `d` | Jump to the next failure and show the first difference or error pane |
| `s` | Save a new problem snapshot, including custom tests |
| `[` / `]` | Previous / next problem in the session |
| `f` | Create the solution file from its template |
| `Tab` / `Shift+Tab` | Next / previous test case |
| `1`–`4` | Switch input, answer, output, and error views |
| `?` | Show all keybindings |
| `q` / `Esc` | Quit |

Sample tests are local feedback, not the judge's final verdict. Comparison trims whitespace at the ends of the complete output; internal whitespace remains significant. Difference positions count lines and Unicode code points after trimming, starting at 1. Output limits are 4 MiB per process stream and 32 MiB combined across samples; a stopped run leaves unchecked cases unjudged. Programs run with your user permissions, and temporary build directories are not a security sandbox. Memory usage is informational, not an enforced limit.

## Help and contributions

For a bug report or feature request, [open an issue](https://github.com/veryshyjelly/eitri/issues). Include your Eitri version (`eitri --version`), operating system, relevant configuration, and steps to reproduce the problem. Debug logging is available with `eitri --debug`; logs are written to `eitri.log` in your operating system's temporary directory.

To work on the CLI, install the Go version required by [go.mod](go.mod), then run:

```sh
go test ./...
go vet ./...
go test -race ./...
go build ./...
```

The documentation website lives in `website/` and requires Node.js 20 or newer:

```sh
npm --prefix website test
npm --prefix website run dev
```

The preview runs at `http://127.0.0.1:4173`. Website tests also use Go; language execution checks depend on the corresponding local toolchains.

## License

[GNU General Public License v2.0](LICENSE).
