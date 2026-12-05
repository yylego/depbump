// Package main: depbump command-line application main package
// Provides automatic package upgrade and management tools
// Supports workspace operations and configurable update strategies
//
// main: depbump 命令行工具入口点
// 提供 Go 模块的自动包升级和管理功能
// 支持工作区操作和可配置的更新策略
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yylego/depbump/depbumpkitcmd"
	"github.com/yylego/depbump/depbumpmodcmd"
	"github.com/yylego/depbump/depbumpsubcmd"
	"github.com/yylego/depbump/depsynctagcmd"
	"github.com/yylego/go-work/workspath"
	"github.com/yylego/osexec"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// main finds the project of the current path and runs the depbump command there
// Commands: module (default), update, bump, sync
//
// main 找到当前路径所在的项目，在项目里执行 depbump 命令
// 命令：module（默认）、update、bump、sync
func main() {
	currentPath := rese.C1(os.Getwd())
	pathInfo, ok := workspath.GetProjectPath(currentPath)
	if !ok {
		fmt.Fprintln(os.Stderr, "no go.mod found in", currentPath, "and its parent directories")
		os.Exit(1)
	}
	zaplog.LOG.Debug("Project path detected", zap.String("path", pathInfo.Root))

	execConfig := osexec.NewCommandConfig().WithDebug().WithPath(pathInfo.Root)

	// The root command runs the module update, same as "depbump module"
	// 根命令执行模块更新，跟 "depbump module" 一样
	var recursive bool
	rootCmd := &cobra.Command{
		SilenceErrors: true,
		SilenceUsage:  true,
		Use:           "depbump",
		Short:         "Upgrade Go module dependencies while keeping the project's Go version locked",
		Long:          "Upgrade Go module dependencies while keeping the project's Go version locked. Running depbump with no subcommand does the same as depbump module.",
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if recursive {
				return depbumpmodcmd.UpdateModulesRecursive(execConfig)
			}
			return depbumpmodcmd.UpdateModules(execConfig)
		},
	}
	rootCmd.Flags().BoolVarP(&recursive, "R", "R", false, "Process modules across workspace")

	rootCmd.AddCommand(depbumpmodcmd.NewModuleCmd(execConfig))
	rootCmd.AddCommand(depbumpsubcmd.NewUpdateCmd(execConfig))
	rootCmd.AddCommand(depsynctagcmd.NewSyncCmd(execConfig))
	rootCmd.AddCommand(depbumpkitcmd.NewBumpCmd(execConfig))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
