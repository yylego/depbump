package depbump

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/runpath"
	"github.com/yylego/syntaxgo/syntaxgo_reflect"
)

func TestGetModuleInfo(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		moduleInfo, err := GetModuleInfo(runpath.PARENT.Path())
		require.NoError(t, err)
		t.Log(neatjsons.S(moduleInfo))
		require.Equal(t, syntaxgo_reflect.GetPkgPathV2[Module](), moduleInfo.Module.Path)
	})

	t.Run("case-2", func(t *testing.T) {
		// A go.mod without the module line returns an error
		// 缺少 module 行的 go.mod 返回错误
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("go 1.26.0\n"), 0600))
		moduleInfo, err := GetModuleInfo(path)
		require.Nil(t, moduleInfo)
		require.EqualError(t, err, "go.mod has no module directive")
	})
}

func TestParseModuleFile(t *testing.T) {
	moduleFile, err := ParseModuleFile(runpath.PARENT.Path())
	require.NoError(t, err)
	require.Equal(t, syntaxgo_reflect.GetPkgPathV2[Module](), moduleFile.Module.Mod.Path)
}

func TestModuleInfo_GetToolchainVersion(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		moduleInfo := &ModuleInfo{Go: "1.26.0"}
		require.Equal(t, "go1.26.0", moduleInfo.GetToolchainVersion())
	})

	t.Run("case-2", func(t *testing.T) {
		// The toolchain line written in go.mod is used
		// go.mod 里有 toolchain 行就用它
		moduleInfo := &ModuleInfo{Go: "1.22.0", Toolchain: "go1.25.0"}
		require.Equal(t, "go1.25.0", moduleInfo.GetToolchainVersion())
	})

	t.Run("case-3", func(t *testing.T) {
		moduleInfo := &ModuleInfo{Go: "1.22"}
		require.Equal(t, "go1.22.0", moduleInfo.GetToolchainVersion())
	})

	t.Run("case-4", func(t *testing.T) {
		moduleInfo := &ModuleInfo{Go: "1.20"}
		require.Equal(t, "go1.20", moduleInfo.GetToolchainVersion())
	})
}

func TestModuleInfo_GetScopedRequires(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\n\ngo 1.26.0\n\nrequire github.com/pkg/errors v0.9.1\n\nrequire go.uber.org/multierr v1.11.0 // indirect\n"), 0600))
	moduleInfo, err := GetModuleInfo(path)
	require.NoError(t, err)

	directDep := &Require{Path: "github.com/pkg/errors", Version: "v0.9.1"}
	indirectDep := &Require{Path: "go.uber.org/multierr", Version: "v1.11.0", Indirect: true}

	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, []*Require{directDep}, moduleInfo.GetScopedRequires(DepCateDirect))
	})

	t.Run("case-2", func(t *testing.T) {
		require.Equal(t, []*Require{indirectDep}, moduleInfo.GetScopedRequires(DepCateIndirect))
	})

	t.Run("case-3", func(t *testing.T) {
		require.Equal(t, []*Require{directDep, indirectDep}, moduleInfo.GetScopedRequires(DepCateEveryone))
	})
}
