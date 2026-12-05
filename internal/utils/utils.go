// Package utils: Common functions supporting depbump package management
// Provides Go version matching checks, stable version detection, and workspace iteration
//
// utils: depbump 包管理的通用工具函数
// 提供 Go 版本匹配检查、稳定版本判断和工作区遍历
package utils

import (
	"fmt"
	"go/version"
	"strings"

	"github.com/yylego/go-work/workspath"
	"github.com/yylego/osexec"
	"github.com/yylego/tint"
	"github.com/yylego/zaplog"
	"golang.org/x/mod/semver"
)

// CanUseGoVersion checks if a package's Go version requirement is satisfied
// Returns true when required <= target (required version is compatible with target)
// Missing required version is treated as compatible (returns true)
// Accepts plain Go versions (e.g., 1.22, 1.22.8) from go.mod files
// Uses standard go/version.Compare to enable accurate toolchain version comparison
//
// CanUseGoVersion 检查包的 Go 版本要求是否满足
// 当 required <= target 时返回 true（需求版本与目标兼容）
// 缺失的需求版本视作兼容（返回 true）
// 接受纯数字格式的 Go 版本（如 1.22, 1.22.8）来自 go.mod 文件
// 使用标准 go/version.Compare 进行准确的工具链版本比较
func CanUseGoVersion(required, target string) bool {
	// Add "go" prefix to match go/version.Compare format
	// 添加 "go" 前缀以匹配 go/version.Compare 格式
	if !strings.HasPrefix(required, "go") {
		required = "go" + required
	}
	if !strings.HasPrefix(target, "go") {
		target = "go" + target
	}
	return version.Compare(required, target) <= 0
}

// IsStableVersion checks if a package version is a stable release
// Returns true when version is valid semver without prerelease and build suffixes
// Filters out versions like v2.0.0-preview.4, v1.0.0-rc1, v1.0.0+incompatible
// Expects version string with "v" prefix from go list -m -versions output
//
// IsStableVersion 检查包版本是否是稳定发布版本
// 对没有预发布后缀和构建后缀（如 +incompatible）的有效 semver 版本返回 true
// 过滤掉如 v2.0.0-preview.4, v1.0.0-rc1, v1.0.0+incompatible 等版本
// 期望带 "v" 前缀的版本字符串来自 go list -m -versions 输出
func IsStableVersion(version string) bool {
	return semver.IsValid(version) && semver.Prerelease(version) == "" && semver.Build(version) == ""
}

// UIProgress formats progress as "(<index>/count)" using a 1-based index
// Example: UIProgress(0, 10) returns "(<1>/10)"
//
// UIProgress 格式化进度显示，使用 1-based 索引
// 示例：UIProgress(0, 10) 返回 "(<1>/10)"
func UIProgress(idx, cnt int) string {
	return fmt.Sprintf("(<%d>/%d)", idx+1, cnt)
}

// ForeachModule invokes the callback on each module found in the command path
// Scans the enclosing module and nested modules with Go source files
//
// ForeachModule 对命令路径下找到的每个模块执行回调
// 扫描所在模块以及含有 Go 源文件的嵌套模块
func ForeachModule(execConfig *osexec.CommandConfig, run func(*osexec.CommandConfig)) {
	moduleRoots := workspath.GetModulePaths(
		execConfig.Path,
		workspath.WithCurrentProject(),
		workspath.ScanDeep(),
		workspath.SkipNoGo(),
	)
	zaplog.SUG.Infoln("Found", tint.CYAN.Sprint(len(moduleRoots)), "modules")

	for idx, modulePath := range moduleRoots {
		zaplog.SUG.Infoln("Module", tint.GREEN.Sprint(UIProgress(idx, len(moduleRoots))), "Processing:", tint.CYAN.Sprint(modulePath))
		run(execConfig.NewConfig().WithPath(modulePath))
	}
}
