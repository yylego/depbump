// Package depbump: Advanced dep update engine with version management
// Implements intelligent dep upgrading with toolchain management
// Supports pattern matching within upgrade output and diagnostics
//
// depbump: 高级依赖更新引擎，带版本控制
// 实现智能依赖升级，包含工具链管理
// 支持升级输出的模式匹配和错误诊断
package depbump

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yylego/depbump/internal/utils"
	"github.com/yylego/erero"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexec"
	"github.com/yylego/tint"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// GetMode defines the approach to get dep versions
// Latest mode gets the newest available version, Update mode gets compatible upgrades
//
// GetMode 定义依赖版本获取策略
// Latest 模式获取最新可用版本，Update 模式获取兼容升级
type GetMode string

const (
	GetModeLatest GetMode = "LATEST" // Get latest available version // 获取最新可用版本
	GetModeUpdate GetMode = "UPDATE" // Get compatible updates // 获取兼容更新
)

// LockToolchain returns a new config that runs go commands with the module's own toolchain (see GetToolchainVersion)
// This locks the module's Go version: go get and go mod tidy return errors when a package needs a more recent Go than that toolchain,
// instead of switching toolchains, so it changes just when someone edits go.mod on purpose
// Use it with each command that writes go.mod
//
// LockToolchain 返回配置的副本，用模块自己的工具链执行 go 命令（见 GetToolchainVersion）
// 以此锁住模块的 Go 版本：包需要比这个工具链更高的 Go 时 go get 和 go mod tidy 报错，而不是切换工具链，
// 只有人主动修改 go.mod 时版本才会变
// 每条会写 go.mod 的命令都要用它
func LockToolchain(execConfig *osexec.CommandConfig, moduleInfo *ModuleInfo) *osexec.CommandConfig {
	return execConfig.NewConfig().WithEnvs([]string{"GOTOOLCHAIN=" + moduleInfo.GetToolchainVersion()})
}

// UpdateModule runs go get on the given package pattern
// Update mode runs "go get -u <pattern>", Latest mode runs "go get <pattern>@latest"
// Pass a config from LockToolchain so the Go version stays locked
//
// UpdateModule 对给定的包路径执行 go get
// Update 模式执行 "go get -u <路径>"，Latest 模式执行 "go get <路径>@latest"
// 使用 LockToolchain 得到的配置，让 Go 版本保持锁定
func UpdateModule(execConfig *osexec.CommandConfig, pattern string, mode GetMode) error {
	var args []string
	switch mode {
	case GetModeLatest:
		args = []string{"get", pattern + "@latest"} // go get <pattern>@latest
	default:
		args = []string{"get", "-u", pattern} // go get -u <pattern>
	}
	zaplog.LOG.Debug("Updating module", zap.String("pattern", pattern), zap.Strings("args", args))

	output, err := execConfig.NewConfig().
		WithMatchMore(true).
		WithMatchPipe(func(line string) bool {
			if upgradeInfo, matched := MatchUpgrade(line); matched {
				zaplog.SUG.Debugln("Upgrade detected:", tint.GREEN.Sprint(neatjsons.S(upgradeInfo)))
				return true
			}
			if mismatch, matched := MatchToolchainVersionMismatch(line); matched {
				zaplog.SUG.Debugln("Toolchain mismatch:", tint.RED.Sprint(neatjsons.S(mismatch)))
				return true
			}
			if sdkInfo, matched := MatchGoDownloadingSdkInfo(line); matched {
				zaplog.SUG.Debugln("Downloading SDK:", tint.CYAN.Sprint(neatjsons.S(sdkInfo)))
				return true
			}
			return false
		}).ExecInPipe("go", args...)
	if err != nil {
		if len(output) > 0 {
			zaplog.SUG.Warnln(string(output))
		}
		return erero.Wro(err)
	}
	zaplog.SUG.Debugln(string(output))
	return nil
}

// TidyModule runs "go mod tidy -e" in the module path
// The -e flag keeps the cleanup going when some packages cannot load
// Pass a config from LockToolchain so the Go version stays locked
//
// TidyModule 在模块路径执行 "go mod tidy -e"
// -e 让部分包加载失败时清理照常进行
// 使用 LockToolchain 得到的配置，让 Go 版本保持锁定
func TidyModule(execConfig *osexec.CommandConfig) error {
	output, err := execConfig.Exec("go", "mod", "tidy", "-e")
	if err != nil {
		if len(output) > 0 {
			zaplog.SUG.Warnln(string(output))
		}
		return fmt.Errorf("go mod tidy: %w", err)
	}
	return nil
}

// UpgradeInfo captures success dep upgrade information
// Parsed from go get command output to track version changes
//
// UpgradeInfo 捕获成功的依赖升级信息
// 从 go get 命令输出解析，跟踪版本变化
type UpgradeInfo struct {
	Module     string `json:"module"`      // Module path that was upgraded // 已升级的模块路径
	OldVersion string `json:"old_version"` // Previous version // 升级前的版本
	NewVersion string `json:"new_version"` // Updated version following upgrade // 升级后的更新版本
}

// Pattern matches: go: upgraded github.com/pkg/errors v0.9.0 => v0.9.1
var regexpMatchUpgrade = regexp.MustCompile(`go: upgraded ([^\s]+) ([^\s]+) => ([^\s]+)`)

// MatchUpgrade parses go get output to extract upgrade information
// Returns upgrade details when the output matches the expected pattern
//
// MatchUpgrade 解析 go get 输出以提取升级信息
// 当输出匹配预期模式时返回升级详情
func MatchUpgrade(outputLine string) (*UpgradeInfo, bool) {
	matches := regexpMatchUpgrade.FindStringSubmatch(outputLine)
	if len(matches) != 4 {
		return nil, false
	}
	return &UpgradeInfo{
		Module:     matches[1],
		OldVersion: matches[2],
		NewVersion: matches[3],
	}, true
}

// ToolchainVersionMismatch represents Go toolchain version support issues
// Contains detailed information about version conflicts during dep updates
//
// ToolchainVersionMismatch 代表 Go 工具链版本兼容性问题
// 包含依赖更新期间版本冲突的详细信息
type ToolchainVersionMismatch struct {
	ModulePath        string `json:"module_path"`         // Module path with version conflict // 存在版本冲突的模块路径
	ModuleVersion     string `json:"module_version"`      // Specific module version // 特定模块版本
	RequiredGoVersion string `json:"required_go_version"` // Minimum required Go version // 所需最低 Go 版本
	RunningGoVersion  string `json:"running_go_version"`  // Active Go version in use // 当前使用的 Go 版本
	Toolchain         string `json:"toolchain"`           // GOTOOLCHAIN environment value // GOTOOLCHAIN 环境变量值
}

// Pattern matches: go: golang.org/x/exp@v0.0.0-20250218142911-aa4b98e5adaa requires go >= 1.23.0 (running go 1.22.8; GOTOOLCHAIN=go1.22.8)
var regexpMatchToolchainMismatch = regexp.MustCompile(`^go: ([^\s]+)@([^\s]+) requires go >= ([^\s]+) \(running go ([^\s]+); GOTOOLCHAIN=([^\s]+)\)$`)

// MatchToolchainVersionMismatch parses toolchain version conflict messages
// Extracts structured information about version mismatches from go command output
//
// MatchToolchainVersionMismatch 解析工具链版本冲突消息
// 从 go 命令输出中提取版本不匹配的结构化信息
func MatchToolchainVersionMismatch(outputLine string) (*ToolchainVersionMismatch, bool) {
	matches := regexpMatchToolchainMismatch.FindStringSubmatch(outputLine)
	if len(matches) != 6 {
		return nil, false
	}
	return &ToolchainVersionMismatch{
		ModulePath:        matches[1],
		ModuleVersion:     matches[2],
		RequiredGoVersion: matches[3],
		RunningGoVersion:  matches[4],
		Toolchain:         matches[5],
	}, true
}

// GoDownloadingSdkInfo captures Go toolchain download information
// Parsed from go command output when toolchain is being downloaded
//
// GoDownloadingSdkInfo 捕获 Go 工具链下载信息
// 从 go 命令输出中解析工具链下载时的信息
type GoDownloadingSdkInfo struct {
	Version  string `json:"version"`  // Go version being downloaded // 正在下载的 Go 版本
	Platform string `json:"platform"` // Target platform (e.g., "linux/amd64") // 目标平台（如 "linux/amd64"）
}

// Pattern matches: go: downloading go1.22.8 (linux/amd64)
var regexpMatchDownloadingSdk = regexp.MustCompile(`^go:\s+downloading\s+(go[\d\.]+)\s+\(([^)]+)\)$`)

// MatchGoDownloadingSdkInfo parses Go toolchain download messages
// Extracts structured information from messages like "go: downloading go1.22.8 (linux/amd64)"
//
// MatchGoDownloadingSdkInfo 解析 Go 工具链下载消息
// 从类似 "go: downloading go1.22.8 (linux/amd64)" 的消息中提取结构化信息
func MatchGoDownloadingSdkInfo(outputLine string) (*GoDownloadingSdkInfo, bool) {
	matches := regexpMatchDownloadingSdk.FindStringSubmatch(outputLine)
	if len(matches) != 3 {
		return nil, false
	}
	return &GoDownloadingSdkInfo{
		Version:  matches[1],
		Platform: matches[2],
	}, true
}

// UpdateDepsConfig provides comprehensive configuration needed in batch package updates
// Supports selective updating based on package categories and source filtering
//
// UpdateDepsConfig 提供批量依赖更新的全面配置
// 支持基于依赖类别和源过滤的选择性更新
type UpdateDepsConfig struct {
	Cate       DepCate // Package type scope // 包类型范围
	Mode       GetMode // Update mode configuration // 更新模式配置
	GitlabOnly bool    // Update just GitLab dependencies // 仅更新 GitLab 包
	SkipGitlab bool    // Skip GitLab dependencies // 跳过 GitLab 包
	GithubOnly bool    // Update just GitHub dependencies // 仅更新 GitHub 包
	SkipGithub bool    // Skip GitHub dependencies // 跳过 GitHub 包
}

// UpdateDeps updates the dependencies matching the configuration, running go get on them one at a time
// Runs with the module's own toolchain, so the Go version stays locked
// Keeps going when one update fails and returns the joined errors at the end
//
// UpdateDeps 按配置逐个更新匹配的依赖，每个依赖执行一次 go get
// 用模块自己的工具链执行，Go 版本保持锁定
// 某个依赖更新失败时继续处理后面的依赖，最后合并返回所有错误
func UpdateDeps(execConfig *osexec.CommandConfig, moduleInfo *ModuleInfo, updateDepsConfig *UpdateDepsConfig) error {
	lockedConfig := LockToolchain(execConfig, moduleInfo)
	var faults []error
	requires := moduleInfo.GetScopedRequires(updateDepsConfig.Cate)
	for idx, dep := range requires {
		zaplog.LOG.Debug("Processing", zap.String("progress", utils.UIProgress(idx, len(requires))), zap.String("path", dep.Path), zap.String("from", dep.Version))

		isGitlab := strings.HasPrefix(dep.Path, "gitlab.")
		isGithub := strings.HasPrefix(dep.Path, "github.com/")
		if (updateDepsConfig.GitlabOnly && !isGitlab) || (updateDepsConfig.SkipGitlab && isGitlab) || (updateDepsConfig.GithubOnly && !isGithub) || (updateDepsConfig.SkipGithub && isGithub) {
			zaplog.LOG.Debug("Skip unselected source", zap.String("path", dep.Path), zap.String("from", dep.Version))
			continue
		}

		if err := UpdateModule(lockedConfig, dep.Path, updateDepsConfig.Mode); err != nil {
			faults = append(faults, fmt.Errorf("update %s: %w", dep.Path, err))
		}
	}
	if len(faults) > 0 {
		return errors.Join(faults...)
	}
	tint.GREEN.ShowMessage("SUCCESS")
	return nil
}
