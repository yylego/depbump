package depbump

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/osexec"
)

func TestLockToolchain(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// Go commands run with the toolchain named in the go line
		// go 命令用 go 行对应的工具链执行
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
		moduleInfo, err := GetModuleInfo(path)
		require.NoError(t, err)
		// Read stdout alone: when the toolchain is not cached, go writes a download notice to stderr
		// 只读 stdout：工具链没缓存时，go 会往 stderr 写一行下载提示
		var stdout bytes.Buffer
		require.NoError(t, LockToolchain(osexec.NewCommandConfig().WithPath(path), moduleInfo).Run("go", []string{"env", "GOVERSION"}, func(command *exec.Cmd) {
			command.Stdout = &stdout
		}))
		require.Equal(t, "go1.26.0\n", stdout.String())
	})

	t.Run("case-2", func(t *testing.T) {
		// The toolchain line wins against the go line
		// 有 toolchain 行时用 toolchain 行
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.22.0\ntoolchain go1.22.8\n"), 0600))
		moduleInfo, err := GetModuleInfo(path)
		require.NoError(t, err)
		var stdout bytes.Buffer
		require.NoError(t, LockToolchain(osexec.NewCommandConfig().WithPath(path), moduleInfo).Run("go", []string{"env", "GOVERSION"}, func(command *exec.Cmd) {
			command.Stdout = &stdout
		}))
		require.Equal(t, "go1.22.8\n", stdout.String())
	})
}

func TestTidyModule(t *testing.T) {
	// The imported package gets its require line
	// 导入的包被补上 require 行
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	moduleInfo, err := GetModuleInfo(path)
	require.NoError(t, err)
	require.NoError(t, TidyModule(LockToolchain(osexec.NewCommandConfig().WithPath(path), moduleInfo)))
	tidied, err := GetModuleInfo(path)
	require.NoError(t, err)
	require.Equal(t, []*Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, tidied.Require)
}

func TestUpdateDeps(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// The direct requirement github.com/pkg/errors is upgraded
		// 直接依赖被升级
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
		moduleInfo, err := GetModuleInfo(path)
		require.NoError(t, err)
		require.NoError(t, UpdateDeps(osexec.NewCommandConfig().WithPath(path), moduleInfo, &UpdateDepsConfig{Cate: DepCateDirect, Mode: GetModeUpdate}))
		updated, err := GetModuleInfo(path)
		require.NoError(t, err)
		require.Equal(t, []*Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, updated.Require)
	})

	t.Run("case-2", func(t *testing.T) {
		// SkipGithub keeps the GitHub module at its version
		// SkipGithub 让 GitHub 依赖保持原版本
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
		moduleInfo, err := GetModuleInfo(path)
		require.NoError(t, err)
		require.NoError(t, UpdateDeps(osexec.NewCommandConfig().WithPath(path), moduleInfo, &UpdateDepsConfig{Cate: DepCateDirect, Mode: GetModeUpdate, SkipGithub: true}))
		updated, err := GetModuleInfo(path)
		require.NoError(t, err)
		require.Equal(t, []*Require{{Path: "github.com/pkg/errors", Version: "v0.9.0"}}, updated.Require)
	})
}

func TestUpdateModule(t *testing.T) {
	projectPath := t.TempDir()
	execConfig := osexec.NewCommandConfig().WithPath(projectPath)
	_, err := execConfig.Exec("go", "mod", "init", "example.com/update-fixture")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(projectPath, "fixture.go"), []byte("package fixture\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	_, err = execConfig.Exec("go", "get", "github.com/pkg/errors@v0.9.0")
	require.NoError(t, err)

	moduleInfo, err := GetModuleInfo(projectPath)
	require.NoError(t, err)
	require.NoError(t, UpdateModule(LockToolchain(execConfig, moduleInfo), "github.com/pkg/errors", GetModeUpdate))
	updated, err := GetModuleInfo(projectPath)
	require.NoError(t, err)
	require.Equal(t, "v0.9.1", updated.Require[0].Version)
}

func TestMatchUpgrade(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		upgradeInfo, matched := MatchUpgrade("go: upgraded github.com/pkg/errors v0.9.0 => v0.9.1")
		require.True(t, matched)
		require.Equal(t, &UpgradeInfo{Module: "github.com/pkg/errors", OldVersion: "v0.9.0", NewVersion: "v0.9.1"}, upgradeInfo)
	})

	t.Run("case-2", func(t *testing.T) {
		upgradeInfo, matched := MatchUpgrade("go: downloading github.com/pkg/errors v0.9.1")
		require.False(t, matched)
		require.Nil(t, upgradeInfo)
	})
}

func TestMatchToolchainVersionMismatch(t *testing.T) {
	mismatch, matched := MatchToolchainVersionMismatch("go: golang.org/x/tools@v0.45.0 requires go >= 1.26.0 (running go 1.25.0; GOTOOLCHAIN=go1.25.0)")
	require.True(t, matched)
	require.Equal(t, &ToolchainVersionMismatch{
		ModulePath:        "golang.org/x/tools",
		ModuleVersion:     "v0.45.0",
		RequiredGoVersion: "1.26.0",
		RunningGoVersion:  "1.25.0",
		Toolchain:         "go1.25.0",
	}, mismatch)
}

func TestMatchGoDownloadingSdkInfo(t *testing.T) {
	sdkInfo, matched := MatchGoDownloadingSdkInfo("go: downloading go1.26.0 (darwin/arm64)")
	require.True(t, matched)
	require.Equal(t, &GoDownloadingSdkInfo{Version: "go1.26.0", Platform: "darwin/arm64"}, sdkInfo)
}
