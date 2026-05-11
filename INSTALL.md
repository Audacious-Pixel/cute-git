# Installing cute-git

A cute terminal UI for your daily git workflow.

## With Go

If you already have a Go toolchain (`go version` ≥ 1.22):

```sh
go install github.com/Audacious-Pixel/cute-git@latest
```

The binary lands in `$(go env GOPATH)/bin/cute-git`. Make sure that directory is on your `PATH`.

## Download a release binary

Grab the `.deb`, `.rpm`, or `.tar.gz` for your OS and arch from the [GitHub Releases page](https://github.com/Audacious-Pixel/cute-git/releases/latest).

### Debian / Ubuntu (one-shot)

```sh
curl -LO https://github.com/Audacious-Pixel/cute-git/releases/latest/download/cute-git_<version>_amd64.deb
sudo dpkg -i cute-git_<version>_amd64.deb
```

Replace `<version>` with the version on the releases page, and `amd64` with `arm64` if you're on an ARM machine.

### Fedora / RHEL (one-shot)

```sh
curl -LO https://github.com/Audacious-Pixel/cute-git/releases/latest/download/cute-git_<version>_amd64.rpm
sudo rpm -i cute-git_<version>_amd64.rpm
```

### macOS / Linux (tarball)

```sh
curl -LO https://github.com/Audacious-Pixel/cute-git/releases/latest/download/cute-git_<version>_<os>_<arch>.tar.gz
tar -xzf cute-git_*.tar.gz
sudo mv cute-git /usr/local/bin/
```

## APT repository (auto-updates)

For automatic updates on Debian / Ubuntu via `apt`, add the cute-git APT repo:

```sh
# 1. Trust the signing key
curl -fsSL https://audacious-pixel.github.io/cute-git/apt/audacious-pixel.gpg \
  | sudo gpg --dearmor -o /usr/share/keyrings/audacious-pixel.gpg

# 2. Add the source
echo "deb [signed-by=/usr/share/keyrings/audacious-pixel.gpg] https://audacious-pixel.github.io/cute-git/apt stable main" \
  | sudo tee /etc/apt/sources.list.d/cute-git.list

# 3. Install
sudo apt update
sudo apt install cute-git
```

After this, `sudo apt upgrade` will pick up new releases automatically.

## Homebrew

_Coming soon._

A `audacious-pixel/tap` Homebrew tap is on the roadmap. Until it ships, please use one of the methods above on macOS.

## Verifying installation

```sh
cute-git --help    # or just: cute-git
```

If you hit any issues, please open an [issue on GitHub](https://github.com/Audacious-Pixel/cute-git/issues).
