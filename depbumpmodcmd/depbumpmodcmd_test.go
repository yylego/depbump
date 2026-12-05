package depbumpmodcmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/depbump"
	"github.com/yylego/osexec"
)

func TestNewModuleCmd(t *testing.T) {
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	cmd := NewModuleCmd(osexec.NewCommandConfig().WithPath(path))
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	moduleInfo, err := depbump.GetModuleInfo(path)
	require.NoError(t, err)
	require.Equal(t, []*depbump.Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, moduleInfo.Require)
}

func TestUpdateModulesRecursive(t *testing.T) {
	// The root module and the nested module are both updated
	// 根模块和嵌套模块都被更新
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	require.NoError(t, os.Mkdir(nested, 0700))
	for _, path := range []string{root, nested} {
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/"+filepath.Base(path)+"\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	}
	require.NoError(t, UpdateModulesRecursive(osexec.NewCommandConfig().WithPath(root)))
	for _, path := range []string{root, nested} {
		moduleInfo, err := depbump.GetModuleInfo(path)
		require.NoError(t, err)
		require.Equal(t, []*depbump.Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, moduleInfo.Require)
	}
}

func TestUpdateModules(t *testing.T) {
	path := t.TempDir()
	execConfig := osexec.NewCommandConfig().WithPath(path)
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
	_, err := execConfig.Exec("go", "get", "github.com/pkg/errors@v0.9.0")
	require.NoError(t, err)

	require.NoError(t, UpdateModules(execConfig))
	moduleInfo, err := depbump.GetModuleInfo(path)
	require.NoError(t, err)
	require.Equal(t, []*depbump.Require{{Path: "github.com/pkg/errors", Version: "v0.9.1"}}, moduleInfo.Require)
}
