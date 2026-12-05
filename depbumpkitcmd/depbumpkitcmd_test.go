package depbumpkitcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/depbump"
	"github.com/yylego/osexec"
)

func TestBumpDeps(t *testing.T) {
	// The direct requirement is bumped to the newest version the locked Go accepts
	// 直接依赖升到锁定的 Go 版本能接受的最新版本
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	require.NoError(t, BumpDeps(osexec.NewCommandConfig().WithPath(path), &BumpDepsConfig{Cate: depbump.DepCateDirect, Mode: depbump.GetModeUpdate}))
	moduleInfo, err := depbump.GetModuleInfo(path)
	require.NoError(t, err)
	require.Equal(t, []*depbump.Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, moduleInfo.Require)
}

func TestBumpDepsRecursive(t *testing.T) {
	// The root module and the nested module are both bumped
	// 根模块和嵌套模块都被升级
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	require.NoError(t, os.Mkdir(nested, 0700))
	for _, path := range []string{root, nested} {
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/"+filepath.Base(path)+"\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	}
	require.NoError(t, BumpDepsRecursive(osexec.NewCommandConfig().WithPath(root), &BumpDepsConfig{Cate: depbump.DepCateDirect, Mode: depbump.GetModeUpdate}))
	for _, path := range []string{root, nested} {
		moduleInfo, err := depbump.GetModuleInfo(path)
		require.NoError(t, err)
		require.Equal(t, []*depbump.Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, moduleInfo.Require)
	}
}

func TestNewBumpKit(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// The target is the toolchain named in the go line
		// 目标版本取 go 行对应的工具链
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.22\n"), 0600))
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		require.Equal(t, "1.22.0", kit.TargetGoVersion)
	})

	t.Run("case-2", func(t *testing.T) {
		// The toolchain line wins against the go line
		// 有 toolchain 行时取 toolchain 行
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.22.0\ntoolchain go1.22.8\n"), 0600))
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		require.Equal(t, "1.22.8", kit.TargetGoVersion)
	})
}

func TestBumpKit_AnalyzeDependencies(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
	kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
	require.NoError(t, err)
	deps, err := kit.AnalyzeDependencies(&BumpDepsConfig{Cate: depbump.DepCateDirect, Mode: depbump.GetModeUpdate})
	require.NoError(t, err)
	require.Equal(t, []*DependencyInfo{{Package: "github.com/pkg/errors", OldDepVersion: "v0.9.0", NewDepVersion: "v0.9.1", NewGoVersion: ""}}, deps)
}

func TestBumpKit_GetVersionList(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
	kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
	require.NoError(t, err)
	versions, err := kit.GetVersionList("github.com/pkg/errors")
	require.NoError(t, err)
	require.Equal(t, []string{"v0.9.1", "v0.9.0", "v0.8.1", "v0.8.0", "v0.7.1", "v0.7.0", "v0.6.0", "v0.5.1", "v0.5.0", "v0.4.0", "v0.3.0", "v0.2.0", "v0.1.0"}, versions)
}

func TestBumpKit_GetPackageGoRequirement(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
	kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
	require.NoError(t, err)

	t.Run("case-1", func(t *testing.T) {
		goVersion, err := kit.GetPackageGoRequirement("golang.org/x/text", "v0.23.0")
		require.NoError(t, err)
		require.Equal(t, "1.23.0", goVersion)
	})

	t.Run("case-2", func(t *testing.T) {
		// The go.mod of this version has no go line
		// 这个版本的 go.mod 没有 go 行
		goVersion, err := kit.GetPackageGoRequirement("github.com/pkg/errors", "v0.9.1")
		require.NoError(t, err)
		require.Equal(t, "", goVersion)
	})
}

func TestBumpKit_SelectBestPackageVersion(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/fixture\ngo 1.25.0\n"), 0600))

	t.Run("case-1", func(t *testing.T) {
		// A tagged version above the current pseudo-version is picked
		// 比当前伪版本新的标签版本被选中
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		kit.MapDepGoVersion["example.com/fixture-dep@v0.0.0-20250101000000-abcdefabcdef"] = "1.20.0"
		kit.MapDepGoVersion["example.com/fixture-dep@v0.1.0"] = "1.20.0"
		packageVersion := kit.SelectBestPackageVersion("example.com/fixture-dep", []string{"v0.1.0"}, "v0.0.0-20250101000000-abcdefabcdef", depbump.GetModeUpdate)
		require.Equal(t, &BestPackageVersion{Version: "v0.1.0", GoVersion: "1.20.0"}, packageVersion)
	})

	t.Run("case-2", func(t *testing.T) {
		// v0.2.0 cannot be fetched offline, so the current v0.1.0 is kept
		// 离线取不到 v0.2.0，保持当前的 v0.1.0
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		kit.MapDepGoVersion["example.invalid/unavailable@v0.1.0"] = "1.20.0"
		packageVersion := kit.SelectBestPackageVersion("example.invalid/unavailable", []string{"v0.2.0", "v0.1.0"}, "v0.1.0", depbump.GetModeUpdate)
		require.Equal(t, &BestPackageVersion{Version: "v0.1.0", GoVersion: "1.20.0"}, packageVersion)
	})

	t.Run("case-3", func(t *testing.T) {
		// A version needing a more recent Go than the module's go line is skipped
		// 需要比模块 go 行更高 Go 版本的版本被跳过
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		kit.MapDepGoVersion["example.com/fixture-dep@v0.3.0"] = "1.26.0"
		kit.MapDepGoVersion["example.com/fixture-dep@v0.2.0"] = "1.25.0"
		packageVersion := kit.SelectBestPackageVersion("example.com/fixture-dep", []string{"v0.3.0", "v0.2.0", "v0.1.0"}, "v0.1.0", depbump.GetModeUpdate)
		require.Equal(t, &BestPackageVersion{Version: "v0.2.0", GoVersion: "1.25.0"}, packageVersion)
	})
}

func TestBumpKit_ApplyUpdates(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// Both go get failures are returned, and go mod tidy passes without adding one
		// 两个 go get 失败都被返回，tidy 通过，不添加错误
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/fixture\ngo 1.25.0\n"), 0600))
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		err = kit.ApplyUpdates([]*DependencyInfo{
			{Package: "example.invalid/one", OldDepVersion: "v0.1.0", NewDepVersion: "v0.2.0"},
			{Package: "example.invalid/two", OldDepVersion: "v0.1.0", NewDepVersion: "v0.2.0"},
		})
		joined, ok := err.(interface{ Unwrap() []error })
		require.True(t, ok)
		require.Len(t, joined.Unwrap(), 2)
	})

	t.Run("case-2", func(t *testing.T) {
		// go mod tidy fails since go.sum is not a file
		// go.sum 是个目录，go mod tidy 失败
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/fixture\ngo 1.25.0\nrequire github.com/pkg/errors v0.9.1\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "fixture.go"), []byte("package fixture\nimport _ \"github.com/pkg/errors\"\n"), 0600))
		require.NoError(t, os.Mkdir(filepath.Join(path, "go.sum"), 0700))
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		err = kit.ApplyUpdates(nil)
		var exitError *exec.ExitError
		require.ErrorAs(t, err, &exitError)
		require.Equal(t, 1, exitError.ExitCode())
	})

	t.Run("case-3", func(t *testing.T) {
		// golang.org/x/text v0.23.0 needs go 1.23.0, so the upgrade fails and the go line stays at 1.22.8
		// golang.org/x/text v0.23.0 需要 go 1.23.0，升级失败，go 行保持 1.22.8
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/fixture\ngo 1.22.8\nrequire golang.org/x/text v0.14.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "fixture.go"), []byte("package fixture\nimport _ \"golang.org/x/text/language\"\n"), 0600))
		kit, err := NewBumpKit(osexec.NewCommandConfig().WithPath(path))
		require.NoError(t, err)
		err = kit.ApplyUpdates([]*DependencyInfo{
			{Package: "golang.org/x/text", OldDepVersion: "v0.14.0", NewDepVersion: "v0.23.0"},
		})
		var exitError *exec.ExitError
		require.ErrorAs(t, err, &exitError)
		moduleInfo, err := depbump.GetModuleInfo(path)
		require.NoError(t, err)
		require.Equal(t, "1.22.8", moduleInfo.Go)
	})
}

func TestNewBumpCmd(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// -E and -L cannot be used at once
		// -E 和 -L 不能同时使用
		cmd := NewBumpCmd(osexec.NewCommandConfig().WithPath(t.TempDir()))
		cmd.SetArgs([]string{"-E", "-L"})
		cmd.SilenceUsage = true
		require.EqualError(t, cmd.Execute(), "if any flags in the group [E L] are set none of the others can be; [E L] were all set")
	})
}
