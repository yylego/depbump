// Package depbumpkitcmd: Package checking and synchronization within Go modules
// Provides intelligent package upgrade tools that prevent Go toolchain contagion
// Implements version analysis and selective upgrades while maintaining Go version matching
// Supports upgrade-first method preventing package downgrades in production systems
//
// depbumpkitcmd: Go 模块的包兼容性检查和同步
// 提供智能包升级工具，防止 Go 工具链传染
// 实现版本分析和选择性升级，同时保持 Go 版本兼容性
// 支持仅升级策略，防止生产系统中的包降级
package depbumpkitcmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yylego/depbump"
	"github.com/yylego/depbump/internal/utils"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexec"
	"github.com/yylego/tern"
	"github.com/yylego/tint"
	"github.com/yylego/zaplog"
	"golang.org/x/mod/semver"
)

// NewBumpCmd creates bump command with intelligent package analysis and upgrade capabilities
//
// NewBumpCmd 创建 bump 命令，提供智能包分析和升级功能
func NewBumpCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	var (
		directMode bool
		upEveryone bool
		upToLatest bool
		recursive  bool
	)

	cmd := &cobra.Command{
		Use:   "bump",
		Short: "Upgrade the dependencies to the newest versions within the locked Go version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := &BumpDepsConfig{
				Cate: tern.BVV(upEveryone, depbump.DepCateEveryone, depbump.DepCateDirect),
				Mode: tern.BVV(upToLatest, depbump.GetModeLatest, depbump.GetModeUpdate),
			}
			if recursive {
				return BumpDepsRecursive(execConfig, config)
			}
			return BumpDeps(execConfig, config)
		},
	}
	cmd.Flags().BoolVarP(&directMode, "D", "D", false, "Bump direct dependencies (default)")
	cmd.Flags().BoolVarP(&upEveryone, "E", "E", false, "Bump direct and indirect dependencies")
	cmd.Flags().BoolVarP(&upToLatest, "L", "L", false, "Include prerelease versions as candidates")
	cmd.Flags().BoolVarP(&recursive, "R", "R", false, "Process dependencies across workspace modules")
	cmd.MarkFlagsMutuallyExclusive("D", "E")
	cmd.MarkFlagsMutuallyExclusive("E", "L")
	return cmd
}

// BumpDepsConfig provides configuration needed in intelligent package bump operations
// Controls package types and upgrade actions with Go version matching
//
// BumpDepsConfig 提供智能包升级操作的配置
// 控制包类别和带 Go 版本匹配的升级行为
type BumpDepsConfig struct {
	Cate depbump.DepCate // Package type used in bump operations // 升级操作的包类型
	Mode depbump.GetMode // Version selection mode // 版本选择模式
}

// BumpDeps analyzes the dependencies of one module and applies the matching upgrades
// Dependencies whose analysis fails are not upgraded, and those errors are returned along with the update errors
//
// BumpDeps 分析单个模块的依赖并应用匹配的升级
// 分析失败的依赖保持原版本，其错误与更新错误一并返回
func BumpDeps(execConfig *osexec.CommandConfig, config *BumpDepsConfig) error {
	kit, err := NewBumpKit(execConfig)
	if err != nil {
		return err
	}
	zaplog.SUG.Infoln("Starting", string(config.Cate), "dependencies analysis - Go", tint.CYAN.Sprint(kit.TargetGoVersion))
	deps, analyzeCause := kit.AnalyzeDependencies(config)
	zaplog.SUG.Debugln("Analysis result:", neatjsons.S(deps))

	zaplog.SUG.Infoln("🔧 Applying", string(config.Cate), "updates...")
	if err := errors.Join(analyzeCause, kit.ApplyUpdates(deps)); err != nil {
		return err
	}
	zaplog.SUG.Infoln("✅", string(config.Cate), "updates success!")
	return nil
}

// BumpDepsRecursive runs BumpDeps on each module across the workspace
//
// BumpDepsRecursive 在工作区的每个模块上执行 BumpDeps
func BumpDepsRecursive(execConfig *osexec.CommandConfig, config *BumpDepsConfig) error {
	var faults []error
	utils.ForeachModule(execConfig, func(moduleExecConfig *osexec.CommandConfig) {
		if err := BumpDeps(moduleExecConfig, config); err != nil {
			faults = append(faults, fmt.Errorf("bump %s: %w", moduleExecConfig.Path, err))
		}
	})
	return errors.Join(faults...)
}

// BumpKit handles package matching validation and intelligent upgrades
// Manages Go version requirements and package version resolution
// Caches the Go version of each checked package version
//
// BumpKit 处理包兼容性验证和智能升级
// 管理 Go 版本要求和包版本解析
// 缓存已检查过的每个包版本的 Go 版本
type BumpKit struct {
	TargetGoVersion string                // Target Go version during matching checks // 目标 Go 版本用于匹配检查
	MapDepGoVersion map[string]string     // Cache containing package Go version requirements // 包 Go 版本要求的缓存
	moduleInfo      *depbump.ModuleInfo   // Module info read from go.mod // 从 go.mod 读取的模块信息
	execConfig      *osexec.CommandConfig // Execution configuration handling command operations // 命令操作的执行配置
}

// NewBumpKit reads the module info and takes its toolchain version as the target Go version
//
// NewBumpKit 读取模块信息，以它的工具链版本作为目标 Go 版本
func NewBumpKit(execConfig *osexec.CommandConfig) (*BumpKit, error) {
	moduleInfo, err := depbump.GetModuleInfo(execConfig.Path)
	if err != nil {
		return nil, err
	}
	return &BumpKit{
		TargetGoVersion: strings.TrimPrefix(moduleInfo.GetToolchainVersion(), "go"),
		MapDepGoVersion: make(map[string]string),
		moduleInfo:      moduleInfo,
		execConfig:      execConfig,
	}, nil
}

// DependencyInfo represents comprehensive information about a package upgrade
// Contains version transition details and Go version requirements
// Used during analysis reporting and upgrade decision making
//
// DependencyInfo 表示包升级的全面信息
// 包含版本转换详情和 Go 版本要求
// 用于分析报告和升级决策制定
type DependencyInfo struct {
	Package       string
	OldDepVersion string
	NewDepVersion string
	NewGoVersion  string // Go version required in new package version // 新包版本需要的 Go 版本
}

// AnalyzeDependencies picks the best upgrade version of each module in the configured scope
// A module whose version list cannot be fetched is left out, and the errors are joined and returned
//
// AnalyzeDependencies 为配置范围内的每个依赖挑选最合适的升级版本
// 取不到版本列表的依赖不参与升级，这些错误合并后返回
func (c *BumpKit) AnalyzeDependencies(config *BumpDepsConfig) ([]*DependencyInfo, error) {
	requires := c.moduleInfo.GetScopedRequires(config.Cate)
	zaplog.SUG.Infoln("Analyzing", tint.CYAN.Sprint(len(requires)), string(config.Cate), "dependencies")

	deps := make([]*DependencyInfo, 0, len(requires))
	var faults []error
	for idx, req := range requires {
		zaplog.SUG.Infoln(utils.UIProgress(idx, len(requires)), "Analyzing", tint.GREEN.Sprint(req.Path))

		versions, err := c.GetVersionList(req.Path)
		if err != nil {
			faults = append(faults, err)
			continue
		}
		packageVersion := c.SelectBestPackageVersion(req.Path, versions, req.Version, config.Mode)

		dep := &DependencyInfo{
			Package:       req.Path,
			OldDepVersion: req.Version,
			NewDepVersion: packageVersion.Version,
			NewGoVersion:  packageVersion.GoVersion,
		}
		if dep.OldDepVersion != dep.NewDepVersion {
			zaplog.SUG.Debugln("Update recommended:", tint.GREEN.Sprint(neatjsons.S(dep)))
		}
		deps = append(deps, dep)
	}
	return deps, errors.Join(faults...)
}

// BestPackageVersion contains the result of intelligent version selection
// Represents the best version choice with associated Go version requirements
// Used to communicate version analysis results between functions
//
// BestPackageVersion 包含智能版本选择的结果
// 表示最优版本选择及其关联的 Go 版本要求
// 用于在函数之间传递版本分析结果
type BestPackageVersion struct {
	Version   string // Selected version // 选中的版本
	GoVersion string // Required Go version // 需要的 Go 版本
}

// SelectBestPackageVersion finds the best matching version within a given package
// Implements upgrade-first approach with Go version compatible constraints
// Returns best available version, maintains current version when upgrade is not possible
//
// SelectBestPackageVersion 找到给定包的最优兼容版本
// 实现仅升级方式，同时遵守 Go 版本兼容约束
// 返回最佳可用版本，如果无法升级则保持当前版本
func (c *BumpKit) SelectBestPackageVersion(pkg string, versions []string, currentVersion string, mode depbump.GetMode) *BestPackageVersion {
	// Compare versions even when the current pseudo-version has no tag.
	// 当前伪版本没有标签时，也按版本大小筛选候选。
	for _, version := range versions {
		if semver.Compare(version, currentVersion) <= 0 {
			continue
		}
		zaplog.SUG.Debugln("Checking version:", tint.CYAN.Sprint(version))

		// Skip unstable versions when mode is UPDATE
		// 当模式是 UPDATE 时跳过不稳定版本
		if mode == depbump.GetModeUpdate && !utils.IsStableVersion(version) {
			zaplog.SUG.Debugln("Skip unstable version:", tint.YELLOW.Sprint(version))
			continue
		}

		goReq, err := c.GetPackageGoRequirement(pkg, version)
		if err != nil {
			zaplog.SUG.Warnln("Skip unverified version:", pkg, version, err)
			continue
		}
		if utils.CanUseGoVersion(goReq, c.TargetGoVersion) {
			packageVersion := &BestPackageVersion{
				Version:   version,
				GoVersion: goReq,
			}
			zaplog.SUG.Debugln("Found best version:", tint.GREEN.Sprint(neatjsons.S(packageVersion)))
			return packageVersion
		}
	}

	// When no compatible upgrade version exists, maintain current version and return its Go requirement
	// 如果没有找到兼容的更新版本，保持当前版本，返回当前版本的 Go 要求
	goReq, err := c.GetPackageGoRequirement(pkg, currentVersion)
	if err != nil {
		zaplog.SUG.Warnln("Cannot check unchanged version:", pkg, currentVersion, err)
	}
	packageVersion := &BestPackageVersion{
		Version:   currentVersion,
		GoVersion: goReq,
	}
	zaplog.SUG.Debugln("Keep current version:", tint.YELLOW.Sprint(neatjsons.S(packageVersion)))
	return packageVersion
}

// GetVersionList lists the known versions of a package, newest first
// Runs "go list -m -versions", which lists versions from earliest to latest
//
// GetVersionList 列出包的已知版本，最新的排在最前
// 执行 "go list -m -versions"，它按从旧到新的顺序列出版本
func (c *BumpKit) GetVersionList(pkg string) ([]string, error) {
	zaplog.SUG.Debugln("Fetching versions:", tint.CYAN.Sprint(pkg))
	output, err := c.execConfig.Exec("go", "list", "-m", "-versions", pkg)
	if err != nil {
		return nil, fmt.Errorf("list versions %s: %w", pkg, err)
	}
	// The first field is the module path, the rest are versions
	// 第一个字段是模块路径，后面的是版本
	parts := strings.Fields(string(output))
	if len(parts) <= 1 {
		return nil, nil
	}
	versions := parts[1:]
	slices.Reverse(versions)
	return versions, nil
}

// GetPackageGoRequirement reads the go line of a package version's go.mod
// Uses "go list -m -json", which fetches just the go.mod file, not the whole module
// The go command ignores the toolchain line in the go.mod of a required module, so just the go line counts
// Returns a blank string when the package has no go.mod / no go line
//
// GetPackageGoRequirement 读取某个包版本 go.mod 中的 go 行
// 使用 "go list -m -json"，只获取 go.mod 文件，不下载整个模块
// go 命令不理会依赖的 toolchain 行，所以只看 go 行
// 包没有 go.mod 或没有 go 行时返回空字符串
func (c *BumpKit) GetPackageGoRequirement(pkgPath, version string) (string, error) {
	moduleVersion := pkgPath + "@" + version
	if cached, exists := c.MapDepGoVersion[moduleVersion]; exists {
		return cached, nil
	}

	zaplog.SUG.Debugln("Fetching go.mod:", tint.CYAN.Sprint(moduleVersion))
	output, err := c.execConfig.Exec("go", "list", "-m", "-json", moduleVersion)
	if err != nil {
		return "", fmt.Errorf("list %s: %w", moduleVersion, err)
	}
	var moduleData struct {
		GoVersion string `json:"GoVersion"`
	}
	if err := json.Unmarshal(output, &moduleData); err != nil {
		return "", fmt.Errorf("parse %s: %w", moduleVersion, err)
	}
	c.MapDepGoVersion[moduleVersion] = moduleData.GoVersion
	return moduleData.GoVersion, nil
}

// ApplyUpdates runs go get on each module whose version changes, then go mod tidy -e
// Runs with the module's own toolchain: an upgrade whose own deps need a more recent Go fails instead of raising the Go version
// Failed updates and the tidy error are joined and returned
//
// ApplyUpdates 对每个版本有变化的依赖执行 go get，再执行 go mod tidy -e
// 用模块自己的工具链执行：升级带进来的下级依赖需要更高 Go 时报错，而不是抬高 Go 版本
// 更新失败和 tidy 的错误合并后返回
func (c *BumpKit) ApplyUpdates(deps []*DependencyInfo) error {
	lockedConfig := depbump.LockToolchain(c.execConfig, c.moduleInfo)
	var faults []error
	for _, dep := range deps {
		if dep.OldDepVersion == dep.NewDepVersion {
			continue
		}
		zaplog.SUG.Debugln("Updating:", tint.GREEN.Sprint(dep.Package))
		if _, err := lockedConfig.Exec("go", "get", dep.Package+"@"+dep.NewDepVersion); err != nil {
			faults = append(faults, fmt.Errorf("go get %s@%s: %w", dep.Package, dep.NewDepVersion, err))
		}
	}
	zaplog.SUG.Infoln("Cleaning up module dependencies")
	faults = append(faults, depbump.TidyModule(lockedConfig))
	return errors.Join(faults...)
}
