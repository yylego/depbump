// Package depbump: Go module dep management and upgrade automation
// Provides comprehensive tools that analyze, update, and manage Go module deps
// Supports both direct and indirect dep handling with version management integration
//
// depbump: Go 模块依赖管理和升级自动化
// 提供全面的工具来分析、更新和管理 Go 模块依赖
// 支持直接和间接依赖处理，集成版本控制
package depbump

import (
	"encoding/json"
	"go/version"
	"os"
	"path/filepath"

	"github.com/yylego/erero"
	"github.com/yylego/osexec"
	"github.com/yylego/osexistpath"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"golang.org/x/mod/modfile"
)

// DepCate defines the type of dependencies to be processed
// Supports filtering: direct, indirect, and complete package types
//
// DepCate 定义要处理的依赖类别
// 支持按直接、间接或所有依赖类型过滤
type DepCate string

const (
	DepCateDirect   DepCate = "DIRECT"   // Direct packages just // 仅直接包
	DepCateIndirect DepCate = "INDIRECT" // Indirect packages just // 仅间接包
	DepCateEveryone DepCate = "EVERYONE" // Each package // 每个包
)

// Module represents the main module information from go.mod
// Contains the module path and related metadata
//
// Module 代表 go.mod 中的主模块信息
// 包含模块路径和相关元数据
type Module struct {
	Path string `json:"Path"` // Module path // 模块路径
}

// Require represents a single dep requirement
// Contains dep path, version, and indirect status
//
// Require 代表单个依赖需求
// 包含依赖路径、版本和间接状态
type Require struct {
	Path     string `json:"Path"`     // Package path // 包路径
	Version  string `json:"Version"`  // Current version // 当前版本
	Indirect bool   `json:"Indirect"` // If indirect package // 是否是间接包
}

// ModuleInfo contains complete module dep information
// Parsed from go mod edit -json output with toolchain details
//
// ModuleInfo 包含完整的模块依赖信息
// 从 go mod edit -json 输出解析，包含工具链详情
type ModuleInfo struct {
	Module    *Module    `json:"Module"`    // Main module info // 主模块信息
	Go        string     `json:"Go"`        // Go version requirement // Go 版本要求
	Toolchain string     `json:"Toolchain"` // Toolchain specification // 工具链规范
	Require   []*Require `json:"Require"`   // Package list // 包列表
}

// GetToolchainVersion returns the toolchain the module accepts, used as the GOTOOLCHAIN value
// Takes the toolchain line when the module writes one, since the module has chosen that toolchain on purpose
// Otherwise takes the go line; from Go 1.21 a language version like "1.22" is not a toolchain name, so it becomes "go1.22.0"
//
// GetToolchainVersion 返回模块接受的工具链，用作 GOTOOLCHAIN 的值
// 模块里有 toolchain 行就用它，因为那是模块主动选定的工具链
// 否则用 go 行；从 Go 1.21 起 "1.22" 这种语言版本不是工具链名，所以写成 "go1.22.0"
func (a *ModuleInfo) GetToolchainVersion() string {
	if a.Toolchain != "" {
		return a.Toolchain
	}
	goVersion := "go" + a.Go
	if version.Lang(goVersion) == goVersion && version.Compare(goVersion, "go1.21") >= 0 {
		return goVersion + ".0"
	}
	return goVersion
}

// GetScopedRequires returns dependencies filtered according to the specified type
// Supports filtering: direct, indirect, and complete package types
//
// GetScopedRequires 返回按指定类别过滤的依赖
// 支持按直接、间接或所有依赖类型过滤
func (a *ModuleInfo) GetScopedRequires(cate DepCate) []*Require {
	var results []*Require
	for _, dep := range a.Require {
		switch cate {
		case DepCateDirect:
			if !dep.Indirect {
				results = append(results, dep)
			}
		case DepCateIndirect:
			if dep.Indirect {
				results = append(results, dep)
			}
		default:
			results = append(results, dep)
		}
	}
	return results
}

// GetModuleInfo executes 'go mod edit -json' and parses module information
// Returns structured data about the module and its dependencies
//
// GetModuleInfo 执行 'go mod edit -json' 并解析模块信息
// 返回关于模块及其依赖的结构化数据
func GetModuleInfo(projectPath string) (*ModuleInfo, error) {
	zaplog.LOG.Debug("Loading module info", zap.String("path", projectPath))
	output, err := osexec.ExecInPath(projectPath, "go", "mod", "edit", "-json")
	if err != nil {
		return nil, erero.Wro(err)
	}
	var moduleInfo ModuleInfo
	if err := json.Unmarshal(output, &moduleInfo); err != nil {
		return nil, erero.Wro(err)
	}
	if moduleInfo.Module == nil || moduleInfo.Module.Path == "" {
		return nil, erero.New("go.mod has no module directive")
	}
	zaplog.LOG.Debug("Module info loaded", zap.String("module", moduleInfo.Module.Path), zap.Int("deps", len(moduleInfo.Require)))
	return &moduleInfo, nil
}

// ParseModuleFile reads and parses the go.mod file using golang.org/x/mod/modfile
// Returns the parsed module file structure enabling advanced manipulation
//
// ParseModuleFile 使用 golang.org/x/mod/modfile 读取和解析 go.mod 文件
// 返回解析后的模块文件结构，用于高级操作
func ParseModuleFile(projectPath string) (*modfile.File, error) {
	const fileName = "go.mod"
	modPath, err := osexistpath.FILE(filepath.Join(projectPath, fileName))
	if err != nil {
		return nil, erero.Wro(err)
	}
	modData, err := os.ReadFile(modPath)
	if err != nil {
		return nil, erero.Wro(err)
	}
	modFile, err := modfile.Parse(fileName, modData, nil)
	if err != nil {
		return nil, erero.Wro(err)
	}
	return modFile, nil
}
