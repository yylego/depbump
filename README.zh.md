<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/depbump/release.yml?branch=main&label=BUILD)](https://github.com/yylego/depbump/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/depbump)](https://pkg.go.dev/github.com/yylego/depbump)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/depbump/main.svg)](https://coveralls.io/github/yylego/depbump?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.26%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/depbump.svg)](https://github.com/yylego/depbump/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/depbump)](https://goreportcard.com/report/github.com/yylego/depbump)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# depbump

升级 Go 模块的依赖，同时锁住项目的 Go 版本。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

## 核心特性

- 🔒 **版本锁定**: 升级依赖时项目的 Go 版本保持不变，要升只能主动修改
- 🎯 **精确选版**: 逐个依赖挑出锁定范围内最新的版本，能升多少升多少
- 🌍 **工作区批量**: 一条命令处理当前路径下的所有模块，不要求 `go.work`
- 🏷️ **标签同步**: 把工作区模块之间的引用版本同步到这些仓库的 Git 标签

## 版本锁定

depbump 最核心的设计：**项目的 Go 版本是锁住的，依赖怎么升都不会把它带着往上抬**。

设计意图：公司、组织和框架项目内部通常有一整套配套的工具链（构建镜像、CI、代码生成、各种内部工具），它们未必支持新版的 Go。升级依赖时，新版依赖常常要求更高的 Go，跟着升就会把项目的 Go 版本一起抬上去，配套工具链随即无法支持。可是也不能因此就不升依赖：一个包新出了两个版本，最新那个要求更高的 Go，上一个往往还在现有版本之内。depbump 要做的就是精确地挑版本，让项目用上尽量新的依赖，同时不动外层的 Go 版本。外层的 Go 版本要不要升，由团队在外部统一决定，决定升了再执行 `go mod edit -go=<新版本>` 单独修改。

- **锁在哪个版本**：go.mod 里有 `toolchain` 行，就锁在这个工具链，这是项目主动选定的版本；没写就锁在 `go` 行（`go 1.22` 这种写法按 `go1.22.0` 处理）
- **怎么锁**：每一条会改写 go.mod 的命令（`go get`、`go mod tidy`），都带上 `GOTOOLCHAIN=<锁定的版本>` 执行
- **超出锁定版本**：某个包需要更高的 Go 时，这次升级报错，go.mod 的版本保持原样，不会悄悄切换工具链
- **想升 Go 版本**：执行 `go mod edit -go=1.26.0`（有 `toolchain` 行的项目用 `go mod edit -toolchain=go1.26.0`），再运行 depbump

## 安装

```bash
go install github.com/yylego/depbump/cmd/depbump@latest
```

## 命令选择

在项目里任意目录运行即可，depbump 会向上找到 go.mod 所在的模块。

| 场景                                  | 命令                                  |
| ------------------------------------- | ------------------------------------- |
| 日常升级依赖，推荐                    | `depbump bump`                        |
| 连同间接依赖一起升                    | `depbump bump -E`                     |
| 允许升到预发布版本                    | `depbump bump -L`                     |
| 处理目录下的所有模块                  | 任意命令加 `-R`，如 `depbump bump -R` |
| 一次升级全部依赖，交给 go 命令求解    | `depbump`                             |
| 逐个依赖升级，按来源筛选              | `depbump update --github-only`        |
| 多个本地模块互相引用，同步到 Git 标签 | `depbump sync tags`                   |

三种升级命令的区别在于版本由谁来挑：

- **bump** 自己挑：查出每个候选版本要求的 Go 版本，选锁定范围内最新的那个，所以很少撞上锁
- **update** 和 **module** 交给 go 命令挑：go 命令总是选最新的，一旦超出锁定版本就报错，这个依赖不升

## 命令说明

### bump

逐个依赖查出可用版本，从新到旧检查每个版本要求的 Go 版本，选锁定范围内最新的那个，再执行 `go get <依赖>@<版本>`，最后执行 `go mod tidy -e`。只升不降：没有合适的新版本时保持原样。

| 参数 | 作用                                               |
| ---- | -------------------------------------------------- |
| `-D` | 只处理直接依赖（默认）                             |
| `-E` | 处理直接依赖和间接依赖，不能与 `-D`、`-L` 同时使用 |
| `-L` | 候选版本包含预发布版本（默认只选正式版本）         |
| `-R` | 处理目录下的所有模块                               |

### update

逐个依赖执行 `go get -u <依赖>`，再执行 `go mod tidy -e`。某个依赖失败时继续处理后面的依赖，最后汇总报错。

| 参数                              | 作用                                                                              |
| --------------------------------- | --------------------------------------------------------------------------------- |
| `-D`                              | 只处理直接依赖（默认）                                                            |
| `-E`                              | 处理直接依赖和间接依赖，不能与 `-D` 同时使用                                      |
| `-L`                              | 改为执行 `go get <依赖>@latest`：这个依赖升到最新，它下面的依赖只升到它要求的版本 |
| `-R`                              | 处理目录下的所有模块                                                              |
| `--github-only` / `--skip-github` | 只处理 / 跳过 `github.com/` 开头的依赖                                            |
| `--gitlab-only` / `--skip-gitlab` | 只处理 / 跳过 `gitlab.` 开头的依赖                                                |

### module

执行 `go get -u ./...` 一次升级模块用到的全部依赖，再执行 `go mod tidy -e`。不带子命令的 `depbump` 就是它。

| 参数 | 作用                 |
| ---- | -------------------- |
| `-R` | 处理目录下的所有模块 |

### sync

用于多个本地模块互相引用的场景：先扫描目录下的所有模块，读出每个模块所在 Git 仓库离当前提交最近的标签，再把各模块对这些模块的直接依赖改成对应的标签版本。只读本地标签，不拉取远程。

| 子命令 | 作用                                        |
| ------ | ------------------------------------------- |
| `tags` | 同步到标签版本，仓库没有标签的跳过          |
| `subs` | 同步到标签版本，仓库没有标签的改用 `latest` |

## 工作区扫描

`-R` 和 `sync` 从运行命令的模块开始扫描，包含这个模块和它下面含有 Go 源文件的嵌套模块，跳过隐藏目录，不要求 `go.work`。每个模块各自按自己的 go.mod 锁定版本，一个模块失败不影响其他模块，最后汇总报错。

## 故障排除

- **报错 `requires go >= ...`**：这个包需要比锁定版本更高的 Go。日常升级改用 `depbump bump`，它会选一个不超出锁定版本的版本；确实要用这个新版本，先用 `go mod edit -go=<新版本>` 升 Go 版本
- **外面设置的 `GOTOOLCHAIN` 不起作用**：depbump 在执行时自己设置 `GOTOOLCHAIN`，外面设置的同名环境变量不起作用
- **某些包加载失败**：`go mod tidy -e` 会跳过加载失败的包继续清理，失败的升级会在最后汇总报出
- **核对升级改动**：先提交 go.mod 和 go.sum，升级完成后用 `git diff` 查看改动，再跑测试

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
