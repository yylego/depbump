// Package depsynctagcmd: Git tag synchronization helping package management
// Provides commands that sync package versions with Git tags across workspace
// Supports latest tag resolution and selective package synchronization
//
// depsynctagcmd: 用于依赖管理的 Git 标签同步
// 提供在工作区中同步依赖版本与 Git 标签的命令
// 支持最新标签解析和选择性依赖同步
package depsynctagcmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yylego/depbump"
	"github.com/yylego/depbump/internal/utils"
	"github.com/yylego/gitgo"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexec"
	"github.com/yylego/zaplog"
)

// NewSyncCmd creates sync command with tag-based synchronization subcommands
//
// NewSyncCmd 创建同步命令，包含基于标签的同步子命令
func NewSyncCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync dependencies to Git tags of workspace modules",
		Long:  "Scan modules from the command path using the workspace scan; sync direct dependencies to the tags of those Git repos.",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(NewSyncTagsCmd(execConfig))
	cmd.AddCommand(NewSyncSubsCmd(execConfig))
	return cmd
}

// NewSyncTagsCmd creates command that synchronizes dependencies to the latest Git tags
// Skips dependencies whose repos have no tag
//
// NewSyncTagsCmd 创建用于将依赖同步到最新 Git 标签的命令
// 仓库没有标签的依赖跳过
func NewSyncTagsCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "tags",
		Short: "Sync to Git tags, skip untagged dependencies",
		Long:  "Scan modules from the command path using the workspace scan; sync direct dependencies to tags in those Git repos. Skip dependencies without tags.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return SyncTags(execConfig, depbump.GetModeUpdate)
		},
	}
}

// NewSyncSubsCmd creates command to sync dependencies with latest tag fallback
// Uses latest when dependencies have no tag
//
// NewSyncSubsCmd 创建用于同步依赖的命令，带有最新版本回退
// 依赖没有标签时使用 latest
func NewSyncSubsCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "subs",
		Short: "Sync to Git tags, use latest when untagged",
		Long:  "Scan modules from the command path using the workspace scan; sync direct dependencies to tags in those Git repos. Use latest when the repo of a scanned module has no tag.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return SyncTags(execConfig, depbump.GetModeLatest)
		},
	}
}

// SyncTags performs Git tag-based package synchronization
// Compares current package versions with Git tags and updates when different
//
// SyncTags 执行基于 Git 标签的依赖同步
// 比较当前依赖版本与 Git 标签，在不同时进行更新
func SyncTags(execConfig *osexec.CommandConfig, mode depbump.GetMode) error {
	zaplog.SUG.Infoln("Starting tag sync, mode:", string(mode))
	pkgTagsMap, err := GetPkgTagsMap(execConfig)
	if err != nil {
		return err
	}
	zaplog.SUG.Debugln("Tags map:", neatjsons.S(pkgTagsMap))
	var faults []error
	utils.ForeachModule(execConfig, func(moduleExecConfig *osexec.CommandConfig) {
		if err := syncModuleTags(moduleExecConfig, mode, pkgTagsMap); err != nil {
			faults = append(faults, fmt.Errorf("sync %s: %w", moduleExecConfig.Path, err))
		}
	})
	return errors.Join(faults...)
}

// syncModuleTags syncs the direct dependencies of one module to the collected tags
//
// syncModuleTags 把单个模块的直接依赖同步到收集到的标签
func syncModuleTags(execConfig *osexec.CommandConfig, mode depbump.GetMode, pkgTagsMap map[string]string) error {
	moduleInfo, err := depbump.GetModuleInfo(execConfig.Path)
	if err != nil {
		return err
	}
	zaplog.SUG.Debugln("Module path:", moduleInfo.Module.Path)
	lockedConfig := depbump.LockToolchain(execConfig, moduleInfo)

	var faults []error
	for _, module := range moduleInfo.GetScopedRequires(depbump.DepCateDirect) {
		pkgTag, ok := pkgTagsMap[module.Path]
		if !ok {
			continue
		}
		if pkgTag == "" {
			if mode != depbump.GetModeLatest {
				continue
			}
			pkgTag = "latest"
		}
		if pkgTag == module.Version {
			zaplog.SUG.Debugln("Version same:", module.Path, module.Version)
			continue
		}
		zaplog.SUG.Debugln("Sync version:", module.Path, module.Version, "=>", pkgTag)

		// No -u here: -u would also upgrade the deps of that module, which can need a more recent Go
		// 这里不加 -u：-u 会连带升级该模块的依赖，可能要求更高的 Go 版本
		output, err := lockedConfig.Exec("go", "get", module.Path+"@"+pkgTag)
		if err != nil {
			faults = append(faults, fmt.Errorf("go get %s@%s: %w", module.Path, pkgTag, err))
			continue
		}
		zaplog.SUG.Debugln("Sync done:", module.Path, module.Version, "=>", pkgTag, string(output))
	}
	return errors.Join(faults...)
}

// GetPkgTagsMap collects tags from Git repos found with the workspace scan
// Maps each module path to the nearest tag of its repo, and to a blank string when the repo has no tag
//
// GetPkgTagsMap 按工作区扫描规则收集各仓库现有的标签
// 把每个模块路径映射到其仓库最近的标签，仓库没有标签时映射到空字符串
func GetPkgTagsMap(execConfig *osexec.CommandConfig) (map[string]string, error) {
	pkgTagsMap := make(map[string]string)
	var faults []error
	utils.ForeachModule(execConfig, func(moduleExecConfig *osexec.CommandConfig) {
		moduleInfo, err := depbump.GetModuleInfo(moduleExecConfig.Path)
		if err != nil {
			faults = append(faults, err)
			return
		}
		tagName, _, err := gitgo.NewGcm(moduleExecConfig.Path, moduleExecConfig).GetLatestTag()
		if err != nil {
			faults = append(faults, fmt.Errorf("read tags at %s: %w", moduleExecConfig.Path, err))
			return
		}
		pkgTagsMap[moduleInfo.Module.Path] = tagName
	})
	return pkgTagsMap, errors.Join(faults...)
}
