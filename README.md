# cute-git

A cute terminal UI for your daily git workflow.

cute-git wraps the handful of git commands you actually run every day — commit + push + new branch, clone a list of repos, fix a tangled remote, undo a mistake — into a friendly TUI so you don't have to remember the flags.

![screenshot](docs/screenshot.png)

## What it does

| Menu                | One line                                                              |
| ------------------- | --------------------------------------------------------------------- |
| ⚡ Git Next          | Commit, push, optionally merge, and start the next branch in a series |
| 🌱 New Repo         | Init this folder, connect it to a fresh remote, and push              |
| 📦 Clone Repos      | Paste a list of git URLs and clone them in parallel                   |
| 🔄 Pull / Sync      | Pull from remote with optional stash and rebase                       |
| 🔀 Switch Branch    | Switch between local and remote branches                              |
| 📦 Stash Manager    | Stash, list, pop, apply, and drop                                     |
| 🔧 Fix Nested .git  | Detect and remove nested `.git` folders                               |
| 🔗 Remotes          | Show, add, change, or remove git remotes                              |
| 🚀 Fix Upstream     | Set the current branch's upstream to `origin/<branch>`                |
| 🔖 Bump Version     | Commit, tag `vX.Y.Z`, and push the branch + tag in one go             |
| 🧰 Settings         | Configure git user identity and install the `git next` alias          |

Every screen has two modes:

- **RUN** — cute-git executes the commands for you
- **COPY** — cute-git shows you the exact commands so you can copy/paste into your terminal

Press <kbd>tab</kbd> to flip between them.

## Install

```sh
go install github.com/Audacious-Pixel/cute-git@latest
```

Or grab a `.deb` / `.rpm` / `.tar.gz` from the [releases page](https://github.com/Audacious-Pixel/cute-git/releases/latest).

For an APT repo with auto-updates, or Homebrew (coming soon), see [INSTALL.md](INSTALL.md).

## Usage

```sh
cd your/project
cute-git
```

Use <kbd>↑</kbd>/<kbd>↓</kbd> to move, <kbd>enter</kbd> to pick, <kbd>esc</kbd> to go back, <kbd>q</kbd> to quit.

## Why?

I kept Googling the same five git incantations every week. Wrapping them in a TUI was faster than learning to type them from memory, and easier than maintaining a wall of shell aliases.

If it saves you time too, [☕ buy me a coffee](https://ko-fi.com/audaciouspixel) — keeps the project alive and the updates coming. No pressure, no paywalls, no "premium tier."

## License

MIT — see [LICENSE](LICENSE).

Made by [Audacious Pixel](https://github.com/Audacious-Pixel) as part of our Plenty Tools initiative.
