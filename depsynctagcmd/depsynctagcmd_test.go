package depsynctagcmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/depbump"
	"github.com/yylego/osexec"
)

func TestNewSyncCmd(t *testing.T) {
	cmd := NewSyncCmd(osexec.NewCommandConfig().WithPath(t.TempDir()))
	var names []string
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
	}
	require.Equal(t, []string{"subs", "tags"}, names)
}

func TestNewSyncTagsCmd(t *testing.T) {
	// Module b depends on module a, and module a has no tag, so its version stays
	// 模块 b 依赖模块 a，模块 a 没有标签，版本保持不变
	root := t.TempDir()
	a := filepath.Join(root, "a")
	require.NoError(t, os.Mkdir(a, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(a, "go.mod"), []byte("module example.com/a\ngo 1.25.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(a, "a.go"), []byte("package a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/b\ngo 1.25.0\nrequire example.com/a v0.1.0\nreplace example.com/a => ./a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "b.go"), []byte("package b\nimport _ \"example.com/a\"\n"), 0600))
	for _, path := range []string{a, root} {
		cfg := osexec.NewCommandConfig().WithPath(path)
		for _, args := range [][]string{{"init", "-b", "main"}, {"add", "go.mod"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "commit", "-m", "Init"}} {
			_, err := cfg.Exec("git", args...)
			require.NoError(t, err)
		}
	}
	cmd := NewSyncTagsCmd(osexec.NewCommandConfig().WithPath(root))
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	moduleInfo, err := depbump.GetModuleInfo(root)
	require.NoError(t, err)
	require.Equal(t, "v0.1.0", moduleInfo.Require[0].Version)
}

func TestNewSyncSubsCmd(t *testing.T) {
	// Module a has no tag, so module b gets it at latest
	// With the replace, latest points to the module on disk, written as the zero pseudo-version
	// 模块 a 没有标签，模块 b 取它的 latest
	// 有 replace 时 latest 就是替换的目录，写成零值伪版本
	root := t.TempDir()
	a := filepath.Join(root, "a")
	require.NoError(t, os.Mkdir(a, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(a, "go.mod"), []byte("module example.com/a\ngo 1.25.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(a, "a.go"), []byte("package a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/b\ngo 1.25.0\nrequire example.com/a v0.1.0\nreplace example.com/a => ./a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "b.go"), []byte("package b\nimport _ \"example.com/a\"\n"), 0600))
	for _, path := range []string{a, root} {
		cfg := osexec.NewCommandConfig().WithPath(path)
		for _, args := range [][]string{{"init", "-b", "main"}, {"add", "go.mod"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "commit", "-m", "Init"}} {
			_, err := cfg.Exec("git", args...)
			require.NoError(t, err)
		}
	}
	cmd := NewSyncSubsCmd(osexec.NewCommandConfig().WithPath(root))
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	moduleInfo, err := depbump.GetModuleInfo(root)
	require.NoError(t, err)
	require.Equal(t, "v0.0.0-00010101000000-000000000000", moduleInfo.Require[0].Version)
}

func TestSyncTags(t *testing.T) {
	// Module a is tagged v0.2.0, so module b moves from v0.1.0 to v0.2.0
	// 模块 a 已有标签 v0.2.0，模块 b 从 v0.1.0 升到 v0.2.0
	root := t.TempDir()
	a := filepath.Join(root, "a")
	require.NoError(t, os.Mkdir(a, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(a, "go.mod"), []byte("module example.com/a\ngo 1.25.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(a, "a.go"), []byte("package a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/b\ngo 1.25.0\nrequire example.com/a v0.1.0\nreplace example.com/a => ./a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "b.go"), []byte("package b\nimport _ \"example.com/a\"\n"), 0600))
	for _, path := range []string{a, root} {
		cfg := osexec.NewCommandConfig().WithPath(path)
		for _, args := range [][]string{{"init", "-b", "main"}, {"add", "go.mod"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "commit", "-m", "Init"}} {
			_, err := cfg.Exec("git", args...)
			require.NoError(t, err)
		}
	}
	_, err := osexec.NewCommandConfig().WithPath(a).Exec("git", "tag", "v0.2.0")
	require.NoError(t, err)
	require.NoError(t, SyncTags(osexec.NewCommandConfig().WithPath(root), depbump.GetModeUpdate))
	moduleInfo, err := depbump.GetModuleInfo(root)
	require.NoError(t, err)
	require.Equal(t, "v0.2.0", moduleInfo.Require[0].Version)
}

func TestGetPkgTagsMap(t *testing.T) {
	// The tagged repo maps to its tag, and the untagged repo maps to a blank string
	// 打了标签的仓库映射到标签，没有标签的仓库映射到空字符串
	root := t.TempDir()
	a := filepath.Join(root, "a")
	require.NoError(t, os.Mkdir(a, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(a, "go.mod"), []byte("module example.com/a\ngo 1.25.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(a, "a.go"), []byte("package a\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/b\ngo 1.25.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "b.go"), []byte("package b\n"), 0600))
	for _, path := range []string{a, root} {
		cfg := osexec.NewCommandConfig().WithPath(path)
		for _, args := range [][]string{{"init", "-b", "main"}, {"add", "go.mod"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "commit", "-m", "Init"}} {
			_, err := cfg.Exec("git", args...)
			require.NoError(t, err)
		}
	}
	_, err := osexec.NewCommandConfig().WithPath(a).Exec("git", "tag", "v0.2.0")
	require.NoError(t, err)
	pkgTagsMap, err := GetPkgTagsMap(osexec.NewCommandConfig().WithPath(root))
	require.NoError(t, err)
	require.Equal(t, map[string]string{"example.com/a": "v0.2.0", "example.com/b": ""}, pkgTagsMap)
}
