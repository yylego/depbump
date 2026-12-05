package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/osexec"
)

func TestUIProgress(t *testing.T) {
	require.Equal(t, "(<1>/10)", UIProgress(0, 10))
}

func TestForeachModule(t *testing.T) {
	// The nested module with Go files is visited, and the one without Go files is skipped
	// 含 Go 文件的嵌套模块被访问，没有 Go 文件的被跳过
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	vacant := filepath.Join(root, "vacant")
	require.NoError(t, os.Mkdir(nested, 0700))
	require.NoError(t, os.Mkdir(vacant, 0700))
	for _, path := range []string{root, nested, vacant} {
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/"+filepath.Base(path)+"\ngo 1.26.0\n"), 0600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "app.go"), []byte("package app\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(nested, "app.go"), []byte("package app\n"), 0600))

	var paths []string
	ForeachModule(osexec.NewCommandConfig().WithPath(root), func(moduleExecConfig *osexec.CommandConfig) {
		paths = append(paths, moduleExecConfig.Path)
	})
	require.Equal(t, []string{root, nested}, paths)
}

// TestCanUseGoVersion validates Go version matching checks
// Tests toolchain version matching validation logic using go/version.Compare
//
// TestCanUseGoVersion 验证 Go 版本匹配检查
// 使用 go/version.Compare 测试工具链版本匹配验证逻辑
func TestCanUseGoVersion(t *testing.T) {
	// Basic version comparison // 基本版本比较
	require.True(t, CanUseGoVersion("1.20", "1.21"))
	require.False(t, CanUseGoVersion("1.21", "1.20"))
	require.True(t, CanUseGoVersion("1.22", "1.22.8"))

	// RC and patch versions // RC 和补丁版本
	require.True(t, CanUseGoVersion("1.22rc1", "1.22.0"))
	require.True(t, CanUseGoVersion("1.22.0", "1.22.1"))

	// Missing required version // 缺失的需求版本
	require.True(t, CanUseGoVersion("", "1.20"))
}

// TestIsStableVersion validates stable version detection logic
// Tests filtering of prerelease versions (preview, rc, beta, alpha) and +incompatible
// Expects version strings with "v" prefix from go list -m -versions output
//
// TestIsStableVersion 验证稳定版本检测逻辑
// 测试预发布版本（preview、rc、beta、alpha）和 +incompatible 的过滤
// 期望带 "v" 前缀的版本字符串来自 go list -m -versions 输出
func TestIsStableVersion(t *testing.T) {
	// Stable versions (from go list output) // 稳定版本（来自 go list 输出）
	require.True(t, IsStableVersion("v1.0.0"))
	require.True(t, IsStableVersion("v1.39.2"))
	require.True(t, IsStableVersion("v1.20.5"))

	// Unstable versions // 不稳定版本
	require.False(t, IsStableVersion("v2.0.0-preview.4"))
	require.False(t, IsStableVersion("v2.0.0-preview.4+incompatible"))
	require.False(t, IsStableVersion("v1.0.0-rc1"))
	require.False(t, IsStableVersion("v1.0.0-beta"))
	require.False(t, IsStableVersion("v1.0.0-alpha"))
	require.False(t, IsStableVersion("v1.0.0+incompatible"))
}
