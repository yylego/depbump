<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/depbump/release.yml?branch=main&label=BUILD)](https://github.com/yylego/depbump/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/depbump)](https://pkg.go.dev/github.com/yylego/depbump)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/depbump/main.svg)](https://coveralls.io/github/yylego/depbump?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.26%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/depbump.svg)](https://github.com/yylego/depbump/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/depbump)](https://goreportcard.com/report/github.com/yylego/depbump)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# depbump

Upgrade Go module dependencies while keeping the project's Go version locked.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Main Features

- 🔒 **Version Lock**: The project's Go version stays the same while dependencies upgrade; raising it takes a deliberate edit
- 🎯 **Precise Selection**: Picks the newest version within the lock, one package at a time, going as high as the lock permits
- 🌍 **Workspace Batch**: One command handles each module below the current path, with no `go.work` needed
- 🏷️ **Tag Sync**: Syncs require versions between workspace modules to the Git tags of those repos

## Version Lock

The core design of depbump: **the project's Go version is locked, and upgrading dependencies does not raise it**.

Design intent: companies, organizations, and framework projects often have a whole matching toolchain in place (build images, CI, code generation, in-house tools), which might not support a more recent Go yet. When upgrading dependencies, a new release of a package often requires a more recent Go, and following it raises the project's Go version too, which that toolchain then cannot handle. Yet that is no reason to stop upgrading dependencies: when a package has two new versions, the newest might need a more recent Go while the one before it fits the current Go version just fine. depbump picks versions with precision, so the project gets dependencies as new as possible while its own Go version stays the same. Raising that Go version is a decision the team makes on its own, as a whole; once decided, run `go mod edit -go=<new version>` to change it as a separate step.

- **Locked version**: when go.mod has a `toolchain` line, the lock is that toolchain, since the project chose it on purpose; otherwise the lock is the `go` line (`go 1.22` is taken as `go1.22.0`)
- **How it locks**: each command that writes go.mod (`go get`, `go mod tidy`) runs with `GOTOOLCHAIN=<locked version>`
- **Beyond the lock**: when a package needs a more recent Go, that upgrade fails and the Go version in go.mod stays as it was, with no silent toolchain switch
- **Raising the Go version**: run `go mod edit -go=1.26.0` (with a `toolchain` line, `go mod edit -toolchain=go1.26.0`), then run depbump

## Installation

```bash
go install github.com/yylego/depbump/cmd/depbump@latest
```

## Choosing a Command

Run it from anywhere inside the project; depbump walks up to the module that holds go.mod.

| Scenario                                                      | Command                                         |
| ------------------------------------------------------------- | ----------------------------------------------- |
| Routine upgrades, recommended                                 | `depbump bump`                                  |
| Upgrade indirect dependencies too                             | `depbump bump -E`                               |
| Allow prerelease versions                                     | `depbump bump -L`                               |
| Handle each module below the current path                     | Add `-R` to the command, e.g. `depbump bump -R` |
| Upgrade the whole module at once, resolved via the go command | `depbump`                                       |
| Upgrade dependencies one at a time, filtered on source        | `depbump update --github-only`                  |
| Sync require versions between workspace modules to Git tags   | `depbump sync tags`                             |

What sets the three upgrade commands apart is who picks the version:

- **bump** picks it: it checks the Go version each candidate version requires and takes the newest one within the lock, so it seldom hits the lock
- **update** and **module** leave it to the go command: the go command always takes the newest one, and when that goes beyond the lock it fails and the package stays as it was

## Command Details

### bump

Lists the versions of each package, checks the Go version each one requires from newest to oldest, takes the newest one within the lock, runs `go get <package>@<version>`, and then runs `go mod tidy -e`. It upgrades and does not downgrade: without a fitting new version, the package stays as it was.

| Flag | Effect                                                                       |
| ---- | ---------------------------------------------------------------------------- |
| `-D` | Handle direct dependencies (default)                                         |
| `-E` | Handle direct and indirect dependencies; cannot be combined with `-D` / `-L` |
| `-L` | Include prerelease versions as candidates (stable versions as the default)   |
| `-R` | Handle each module below the current path                                    |

### update

Runs `go get -u <package>` on the dependencies one at a time, then `go mod tidy -e`. When one fails it moves on to the next, and reports the errors as a group at the end.

| Flag                              | Effect                                                                                                                                      |
| --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `-D`                              | Handle direct dependencies (default)                                                                                                        |
| `-E`                              | Handle direct and indirect dependencies; cannot be combined with `-D`                                                                       |
| `-L`                              | Run `go get <package>@latest` instead: the package goes to its newest version, and its own dependencies just go to the versions it requires |
| `-R`                              | Handle each module below the current path                                                                                                   |
| `--github-only` / `--skip-github` | Handle just / skip dependencies starting with `github.com/`                                                                                 |
| `--gitlab-only` / `--skip-gitlab` | Handle just / skip dependencies starting with `gitlab.`                                                                                     |

### module

Runs `go get -u ./...` to upgrade the module's dependencies at once, then `go mod tidy -e`. Running `depbump` with no subcommand does the same.

| Flag | Effect                                    |
| ---- | ----------------------------------------- |
| `-R` | Handle each module below the current path |

### sync

Made to sync the require versions between workspace modules: it scans each module below the current path, reads the nearest tag to the current commit in the Git repo of each module, and then sets the direct dependencies on those modules to the matching tag versions. It reads the tags on disk and does not fetch remote ones.

| Subcommand | Effect                                                       |
| ---------- | ------------------------------------------------------------ |
| `tags`     | Sync to tag versions, skipping repos without tags            |
| `subs`     | Sync to tag versions, using `latest` with repos without tags |

## Workspace Scan

`-R` and `sync` scan from the module where the command runs, covering that module and the nested modules below it that contain Go source files, skipping hidden directories, with no `go.work` needed. Each module is locked to the version in its own go.mod, a failing module does not stop the others, and the errors are reported as a group at the end.

## Troubleshooting

- **Message `requires go >= ...`**: the package needs a more recent Go than the locked version. With routine upgrades use `depbump bump`, which picks a version within the lock; to use that new version regardless, raise the Go version with `go mod edit -go=<new version>` first
- **A `GOTOOLCHAIN` set outside has no effect**: depbump sets `GOTOOLCHAIN` itself when running, so a `GOTOOLCHAIN` set outside has no effect
- **Some packages cannot load**: `go mod tidy -e` skips packages that cannot load and keeps cleaning up, and the failed upgrades are reported as a group at the end
- **Reviewing the changes**: commit go.mod and go.sum first, then once the upgrade is done, check the changes with `git diff` and run the tests

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes with comprehensive tests
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`) ensuring backward compatible code
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
