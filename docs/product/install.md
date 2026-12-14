---
type: Product Documentation
title: "Install okf-go"
description: "How to install okf-go as a Go tool pinned in a module, from the Homebrew tap, from an RPM or DEB package, from a release archive, or with go install."
summary: "Pin okf-go in go.mod with go get -tool and run it as go tool okf-go, or install the binary from the katalystng/public Homebrew tap, a release package or archive, or go install."
tags:
  - how-to
  - install
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Install okf-go

Pick one route. A repository that checks its docs in CI pins okf-go as a Go tool, so every contributor and every build runs the same version.

## Pin it as a Go tool

In the Go module that holds the bundle:

```sh
go get -tool github.com/katalystng/okf-go/cmd/okf-go@latest
go tool okf-go check docs
```

The `tool` directive in `go.mod` records the version, and Dependabot proposes each new release as an update. Pin a tag in place of `@latest` to choose one, such as `@v0.7.0`.

## Install with Homebrew

On macOS or Linux, from Katalyst's public tap:

```sh
brew tap katalystng/public
brew trust katalystng/public
brew install okf-go
```

`brew trust` is a one-time step. Homebrew loads packages from a tap outside its own only after the tap is trusted. `brew upgrade okf-go` follows new releases.

## Install an RPM or DEB package

Each [release](https://github.com/katalystng/okf-go/releases) carries an RPM and a DEB package for Linux on amd64 and arm64. Download the one for your system, then install the file.

On RHEL, Fedora, and other RPM-based systems:

```sh
sudo dnf install ./okf-go_*_linux_amd64.rpm
```

On Debian, Ubuntu, and other DEB-based systems:

```sh
sudo apt install ./okf-go_*_linux_amd64.deb
```

The package installs `/usr/bin/okf-go`. The packages come from the release page alone, with no package repository behind them, so a new release is a new download.

## Install from a release archive

Each release also carries a tar.gz archive for macOS and Linux on amd64 and arm64, named as `okf-go_0.7.0_darwin_arm64.tar.gz`. `checksums.txt` holds the SHA-256 of every download. Check the archive, unpack it, and put `okf-go` on your `PATH`:

```sh
grep okf-go_0.7.0_linux_amd64.tar.gz checksums.txt | sha256sum -c -
tar -xzf okf-go_0.7.0_linux_amd64.tar.gz okf-go
sudo install okf-go /usr/local/bin/
```

On macOS, `shasum -a 256 -c -` takes the place of `sha256sum -c -`.

## Build with go install

With a Go toolchain, on any platform Go supports:

```sh
go install github.com/katalystng/okf-go/cmd/okf-go@latest
```

## Confirm the install

```sh
okf-go -h
```

The usage lists every command the installed version has. [Command line](cli.md) shows the full usage.
