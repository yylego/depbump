// Package depbumpmodcmd: Command-line interface to update Go modules
// Provides module command with -R flag using go get -u ./...
// Supports workspace operations with recursive module processing
//
// depbumpmodcmd: 更新 Go 模块的命令行接口
// 提供带有 -R 标志的 module 命令，使用 go get -u ./... 处理模块更新
// 支持递归处理工作区中的模块
package depbumpmodcmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yylego/depbump"
	"github.com/yylego/depbump/internal/utils"
	"github.com/yylego/osexec"
	"github.com/yylego/tint"
	"github.com/yylego/zaplog"
)

// NewModuleCmd creates command to update Go modules
// Uses -R flag to enable recursive mode
//
// NewModuleCmd 创建更新 Go 模块的命令
// 使用 -R 标志启用递归模式
func NewModuleCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	var recursive bool

	cmd := &cobra.Command{
		Use:   "module",
		Short: "Update module dependencies",
		Long:  "Update module dependencies using go get -u ./...",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if recursive {
				return UpdateModulesRecursive(execConfig)
			}
			return UpdateModules(execConfig)
		},
	}
	cmd.Flags().BoolVarP(&recursive, "R", "R", false, "Process modules across workspace")
	return cmd
}

// UpdateModules runs go get -u ./... with the module's own toolchain, then go mod tidy -e
// The cleanup runs regardless of update errors, and both errors are returned
//
// UpdateModules 用模块自己的工具链执行 go get -u ./...，再执行 go mod tidy -e
// 更新失败时照样执行 tidy，两个错误一并返回
func UpdateModules(execConfig *osexec.CommandConfig) error {
	zaplog.SUG.Infoln("Starting module update:", tint.CYAN.Sprint(execConfig.Path))
	moduleInfo, err := depbump.GetModuleInfo(execConfig.Path)
	if err != nil {
		return err
	}
	lockedConfig := depbump.LockToolchain(execConfig, moduleInfo)
	updateCause := depbump.UpdateModule(lockedConfig, "./...", depbump.GetModeUpdate)
	return errors.Join(updateCause, depbump.TidyModule(lockedConfig))
}

// UpdateModulesRecursive executes module updates across workspace modules
//
// UpdateModulesRecursive 在工作区模块中执行模块更新
func UpdateModulesRecursive(execConfig *osexec.CommandConfig) error {
	var faults []error
	utils.ForeachModule(execConfig, func(moduleExecConfig *osexec.CommandConfig) {
		if err := UpdateModules(moduleExecConfig); err != nil {
			faults = append(faults, fmt.Errorf("update %s: %w", moduleExecConfig.Path, err))
		}
	})
	return errors.Join(faults...)
}
