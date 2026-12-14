# Changelog

## [0.7.0](https://github.com/katalystng/okf-go/compare/v0.6.0...v0.7.0) (2026-12-14)


### Features

* adopt OKF v0.3 ([#26](https://github.com/katalystng/okf-go/issues/26)) ([64d6557](https://github.com/katalystng/okf-go/commit/64d6557bc4366a48abf062ad9bb2afaf775d6a05))

## [0.6.0](https://github.com/katalystng/okf-go/compare/v0.5.0...v0.6.0) (2026-12-10)


### Features

* **viz:** render mermaid code blocks as diagrams ([#24](https://github.com/katalystng/okf-go/issues/24)) ([f3d60f1](https://github.com/katalystng/okf-go/commit/f3d60f108b9f333fdcb4c0fd75da483c524564fc))

## [0.5.0](https://github.com/katalystng/okf-go/compare/v0.4.0...v0.5.0) (2026-12-02)


### Features

* **check:** skip the links of verbatim records, by type ([#19](https://github.com/katalystng/okf-go/issues/19)) ([f27f850](https://github.com/katalystng/okf-go/commit/f27f850bd175a812ac16338993e49ff8c64c0a74))

## [0.4.0](https://github.com/katalystng/okf-go/compare/v0.3.0...v0.4.0) (2026-12-01)


### Features

* publish RPM and DEB packages with each release ([#17](https://github.com/katalystng/okf-go/issues/17)) ([0832ce1](https://github.com/katalystng/okf-go/commit/0832ce1e46ecb827ae7eb03812cf0ad229d0d1d1))

## [0.3.0](https://github.com/katalystng/okf-go/compare/v0.2.1...v0.3.0) (2026-12-01)


### ⚠ BREAKING CHANGES

* the install path is `github.com/katalystng/okf-go/cmd/okf-go` and the command is `okf-go`. A module that pins the tool re-runs `go get -tool` with the new path and calls `go tool okf-go`.

### Features

* publish a Homebrew cask with each release ([#14](https://github.com/katalystng/okf-go/issues/14)) ([38f1dc2](https://github.com/katalystng/okf-go/commit/38f1dc281002314368835fd66b1a526ad16f3ac8))
* publish release binaries with GoReleaser ([#13](https://github.com/katalystng/okf-go/issues/13)) ([05cbae7](https://github.com/katalystng/okf-go/commit/05cbae76fd0d5418b8644fbc109bc9158cafe195))
* rename the command to okf-go ([#11](https://github.com/katalystng/okf-go/issues/11)) ([0881999](https://github.com/katalystng/okf-go/commit/08819991229d5e5b8de10fa38c2281e0ca8e1696))

## [0.2.1](https://github.com/katalystng/okf-go/compare/v0.2.0...v0.2.1) (2026-11-09)


### Bug Fixes

* **viz:** keep the whole graph in frame on first load ([#5](https://github.com/katalystng/okf-go/issues/5)) ([e92f99e](https://github.com/katalystng/okf-go/commit/e92f99e9d79c059f5a20a6b7d86a4a3b0eb43fc9))

## [0.2.0](https://github.com/katalystng/okf-go/compare/v0.1.0...v0.2.0) (2026-11-09)


### Features

* **viz:** show summary and open a source's concept from the detail pane ([#3](https://github.com/katalystng/okf-go/issues/3)) ([b243c2f](https://github.com/katalystng/okf-go/commit/b243c2fdf65cdf85d269dfd989fc32316936b6d8))

## 0.1.0 (2026-11-09)


### Features

* okf check and okf viz for OKF v0.2 bundles ([5a89d2d](https://github.com/katalystng/okf-go/commit/5a89d2d6d0247ddf75288b11810c06d21c58af2b))
