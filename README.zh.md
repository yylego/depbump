[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/depbump/release.yml?branch=main&label=BUILD)](https://github.com/yylego/depbump/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/depbump)](https://pkg.go.dev/github.com/yylego/depbump)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/depbump/main.svg)](https://coveralls.io/github/yylego/depbump?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25+-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/depbump.svg)](https://github.com/yylego/depbump/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/depbump)](https://goreportcard.com/report/github.com/yylego/depbump)

# depbump

检查并升级 Go 模块中的过时依赖，支持版本升级功能。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🔄 **智能包升级**: 自动检测和升级过时的 Go 模块包
⚡ **多种更新策略**: 支持直接包、间接包和全部包更新
🧠 **Go 版本匹配**: 智能分析防止升级过程中的工具链传染
🎯 **版本管理集成**: 集成 Git 标签同步，确保包版本一致性
🌍 **源过滤支持**: 支持 GitHub/GitLab 源的选择性更新
📋 **工作区支持**: 支持 Go workspace 跨模块批量包管理

## 安装

```bash
go install github.com/yylego/depbump/cmd/depbump@latest
```

## 使用方法

### 基础用法

```bash
# 基本模块更新（更新 go.mod 依赖）
cd project-path && depbump

# 在工作区所有模块中更新模块依赖
cd project-path && depbump -R

# 更新模块依赖（同 depbump，显式指定）
cd project-path && depbump module

# 在工作区所有模块中更新模块依赖（同 depbump -R）
cd project-path && depbump module -R

# 更新直接依赖（默认，-D 可选）
cd project-path && depbump update
cd project-path && depbump update -D

# 更新每个依赖（直接 + 间接）
cd project-path && depbump update -E

# 更新到最新版本（包含预发布版本）
cd project-path && depbump update -L

# 在工作区所有模块中更新
cd project-path && depbump update -R

# 组合标志
cd project-path && depbump update -D -R    # 直接依赖 + 递归
cd project-path && depbump update -DR      # 同上
cd project-path && depbump update -E -R    # 每个依赖 + 递归
cd project-path && depbump update -ER      # 同上
```

### 高级用法

```bash
# 仅更新 GitHub 依赖
depbump update --github-only

# 跳过 GitLab 依赖
depbump update --skip-gitlab

# 仅更新 GitLab 依赖
depbump update --gitlab-only

# 跳过 GitHub 依赖
depbump update --skip-github

# 与其他标志组合
depbump update -E --github-only

# 同步依赖到 Git 标签版本
depbump sync tags

# 同步依赖，缺失标签时使用最新版本
depbump sync subs
```

### 智能依赖管理

```bash
# 智能 Go 版本兼容性检查和升级（默认：直接依赖）
# 防止升级依赖时的 Go 工具链传染
depbump bump

# 升级每个包（直接 + 间接），带 Go 版本兼容性检查
depbump bump -E

# 升级到最新版本（包含预发布版本）
depbump bump -L

# 在工作区所有模块中升级
depbump bump -R

# 组合标志
depbump bump -D -R          # 直接依赖 + 递归
depbump bump -DR            # 同上
depbump bump -E -R          # 每个依赖 + 递归
depbump bump -ER            # 同上

# 注意：-D 和 -E 互斥，-E 和 -L 互斥
```

**`bump` 命令特性：**

- 🧠 **Go 版本兼容性**: 分析每个依赖的 Go 版本要求
- 🚫 **工具链传染防护**: 避免强制工具链变更的升级
- ⬆️ **仅升级方式**: 永不降级现有依赖
- 📊 **智能分析**: 显示版本转换和 Go 版本要求
- 🔄 **工作区集成**: 高效处理多个 Go 模块

### 命令结构

- **depbump**: 默认模块更新（同 `depbump module`）
  - `-R`: 在工作区所有模块中更新
- **module**: 使用 `go get -u ./...` 更新模块依赖
  - `-R`: 在工作区所有模块中更新
- **update**: 带过滤选项的依赖更新
  - `-D`: 更新直接依赖（默认）
  - `-E`: 更新每个依赖（直接 + 间接）
  - `-L`: 使用最新版本（包含预发布版本）
  - `-R`: 在工作区所有模块中更新
  - `--github-only` / `--skip-github`: GitHub 过滤
  - `--gitlab-only` / `--skip-gitlab`: GitLab 过滤
  - 注意：`-D` 和 `-E` 互斥
- **bump**: 智能 Go 版本兼容性升级
  - `-D`: 升级直接依赖（默认）
  - `-E`: 升级每个依赖（直接 + 间接）
  - `-L`: 使用最新版本（包含预发布版本）
  - `-R`: 在工作区所有模块中升级
  - 注意：`-D` 和 `-E` 互斥，`-E` 和 `-L` 互斥
- **sync**: Git 标签同步
  - **tags**: 同步到 Git 标签版本
  - **subs**: 同步，缺失标签时使用最新版本

## 功能说明

### 智能依赖管理

depbump 提供了智能的依赖管理功能，能够：

- 自动解析 `go.mod` 文件中的依赖信息
- 检测可用的升级版本
- 处理版本兼容性问题
- 支持 Go toolchain 版本管理

### 工作区集成

支持 Go 1.18+ 的工作区功能：

- 自动发现工作区中的所有模块
- 批量处理多个模块的依赖更新
- 保持工作区依赖的一致性
- 自动执行 `go work sync`

### Git 标签同步

提供与 Git 标签的集成功能：

- 同步依赖版本到对应的 Git 标签
- 支持标签版本验证
- 处理缺失标签的情况

## 命令参考

### 更新命令

```bash
# 更新模块依赖（默认操作）
depbump

# 在工作区所有模块中更新模块依赖
depbump -R

# 更新模块依赖（显式指定）
depbump module

# 在工作区所有模块中更新模块依赖（同 depbump -R）
depbump module -R

# 更新直接依赖（默认）
depbump update

# 更新每个依赖（直接 + 间接）
depbump update -E

# 更新到最新版本
depbump update -L

# 在工作区所有模块中更新
depbump update -R

# 组合标志
depbump update -DR
depbump update -ER
```

### Bump 命令

```bash
# 智能升级，带 Go 版本兼容性检查
depbump bump

# 升级每个依赖
depbump bump -E

# 在工作区所有模块中升级
depbump bump -R

# 组合标志
depbump bump -DR
depbump bump -ER
```

### 同步命令

```bash
# 同步依赖到其 Git 标签版本
depbump sync tags

# 同步依赖，带最新版本回退
depbump sync subs
```

### 过滤示例

```bash
# GitHub/GitLab 特定更新
depbump update --github-only        # 仅更新 GitHub 依赖
depbump update --skip-github        # 跳过 GitHub 依赖
depbump update --gitlab-only        # 仅更新 GitLab 依赖
depbump update --skip-gitlab        # 跳过 GitLab 依赖

# 组合标志
depbump update -E --github-only
depbump update -L --skip-gitlab
```

## 故障排除

### 常见问题

1. **工具链版本不匹配**
   - depbump 自动管理 Go 工具链版本
   - 使用项目 go.mod 中的 Go 版本确保兼容性
   - 如需要可设置 GOTOOLCHAIN 环境变量

2. **依赖冲突**
   - 更新后运行 `go mod tidy -e` 进行清理
   - 使用 `depbump update -D` 而非 `depbump update -E` 以获得更安全的更新
   - 检查 go.mod 中的不兼容版本约束

3. **工作区问题**
   - 确保 go.work 文件存在以使用工作区命令
   - 运行 `depbump sync` 同步工作区依赖
   - 检查所有模块是否正确列在 go.work 中

## 技巧和最佳实践

- **从直接依赖开始**: 使用 `depbump update`（默认）进行更安全的更新
- **更新后测试**: 依赖更新后务必运行测试
- **使用版本控制**: 大型更新前提交 go.mod/go.sum
- **渐进式更新**: 逐步更新依赖，不要一次全部更新
- **监控破坏性变更**: 先使用 `depbump update` 再使用 `depbump update -L`
- **使用 bump 命令**: 使用 `depbump bump` 防止 Go 工具链传染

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

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/depbump.svg?variant=adaptive)](https://starchart.cc/yylego/depbump)
