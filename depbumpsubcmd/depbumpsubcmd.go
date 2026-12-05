// Package depbumpsubcmd: Command-line interface to update deps
// Provides update command with -D/-E/-L/-R flags
// Supports workspace operations with configurable filtering and update strategies
//
// depbumpsubcmd: 更新依赖的命令行接口
// 提供带有 -D/-E/-L/-R 标志的 update 命令
// 支持带有可配置过滤和更新策略的工作区操作
package depbumpsubcmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yylego/depbump"
	"github.com/yylego/depbump/internal/utils"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexec"
	"github.com/yylego/tern"
	"github.com/yylego/tint"
	"github.com/yylego/zaplog"
)

// NewUpdateCmd creates update command with -D/-E/-L/-R flags
//
// NewUpdateCmd 创建 update 命令，使用 -D/-E/-L/-R 标志
func NewUpdateCmd(execConfig *osexec.CommandConfig) *cobra.Command {
	var (
		directMode bool
		upEveryone bool
		upToLatest bool
		recursive  bool
	)
	config := &depbump.UpdateDepsConfig{}

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update dependencies",
		Long:  "Update dependencies with various strategies and filtering options.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			config.Cate = tern.BVV(upEveryone, depbump.DepCateEveryone, depbump.DepCateDirect)
			config.Mode = tern.BVV(upToLatest, depbump.GetModeLatest, depbump.GetModeUpdate)
			if recursive {
				return updateDepsRecursive(execConfig, config)
			}
			return updateDeps(execConfig, config)
		},
	}
	cmd.Flags().BoolVarP(&directMode, "D", "D", false, "Update direct dependencies (default)")
	cmd.Flags().BoolVarP(&upEveryone, "E", "E", false, "Update direct and indirect dependencies")
	cmd.Flags().BoolVarP(&upToLatest, "L", "L", false, "Run go get <package>@latest instead of go get -u <package>")
	cmd.Flags().BoolVarP(&recursive, "R", "R", false, "Process dependencies across workspace modules")
	cmd.Flags().BoolVarP(&config.GitlabOnly, "gitlab-only", "", false, "Update GitLab dependencies")
	cmd.Flags().BoolVarP(&config.SkipGitlab, "skip-gitlab", "", false, "Skip GitLab dependencies")
	cmd.Flags().BoolVarP(&config.GithubOnly, "github-only", "", false, "Update GitHub dependencies")
	cmd.Flags().BoolVarP(&config.SkipGithub, "skip-github", "", false, "Skip GitHub dependencies")
	cmd.MarkFlagsMutuallyExclusive("D", "E")
	return cmd
}

// updateDeps updates the dependencies of one module, then runs go mod tidy -e
// The cleanup runs regardless of update errors, and both errors are returned
//
// updateDeps 更新单个模块的依赖，再执行 go mod tidy -e
// 更新失败时照样执行 tidy，两个错误一并返回
func updateDeps(execConfig *osexec.CommandConfig, config *depbump.UpdateDepsConfig) error {
	zaplog.SUG.Infoln("Starting", string(config.Cate), "update:", tint.CYAN.Sprint(execConfig.Path))
	zaplog.SUG.Debugln("Update config:", neatjsons.S(config))

	moduleInfo, err := depbump.GetModuleInfo(execConfig.Path)
	if err != nil {
		return err
	}
	updateCause := depbump.UpdateDeps(execConfig, moduleInfo, config)
	return errors.Join(updateCause, depbump.TidyModule(depbump.LockToolchain(execConfig, moduleInfo)))
}

// updateDepsRecursive executes package updates across workspace modules
//
// updateDepsRecursive 在工作区模块中执行包更新
func updateDepsRecursive(execConfig *osexec.CommandConfig, config *depbump.UpdateDepsConfig) error {
	var faults []error
	utils.ForeachModule(execConfig, func(moduleExecConfig *osexec.CommandConfig) {
		if err := updateDeps(moduleExecConfig, config); err != nil {
			faults = append(faults, fmt.Errorf("update %s: %w", moduleExecConfig.Path, err))
		}
	})
	return errors.Join(faults...)
}
