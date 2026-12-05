package depbumpsubcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/osexec"
)

func TestNewUpdateCmd(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// Dependencies that cannot be fetched make the update return the go exit code
		// 取不到的依赖让更新失败，带出 go 命令的退出码
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire (\nexample.invalid/one v0.1.0\nexample.invalid/two v0.1.0\n)\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\n"), 0600))
		cmd := NewUpdateCmd(osexec.NewCommandConfig().WithPath(path))
		cmd.SetArgs([]string{})
		err := cmd.Execute()
		var exitError *exec.ExitError
		require.ErrorAs(t, err, &exitError)
		require.Equal(t, 1, exitError.ExitCode())
	})

	t.Run("case-2", func(t *testing.T) {
		// The same failure in recursive mode
		// 递归模式下同样报错
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire example.invalid/one v0.1.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\n"), 0600))
		cmd := NewUpdateCmd(osexec.NewCommandConfig().WithPath(path))
		cmd.SetArgs([]string{"-R"})
		err := cmd.Execute()
		var exitError *exec.ExitError
		require.ErrorAs(t, err, &exitError)
		require.Equal(t, 1, exitError.ExitCode())
	})

	t.Run("case-3", func(t *testing.T) {
		// GitHub dependencies are skipped, and go mod tidy fails since go.sum is not a file
		// 跳过 GitHub 依赖，go.sum 是个目录所以 go mod tidy 失败
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\nrequire github.com/pkg/errors v0.9.1\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"github.com/pkg/errors\"\n"), 0600))
		require.NoError(t, os.Mkdir(filepath.Join(path, "go.sum"), 0700))
		cmd := NewUpdateCmd(osexec.NewCommandConfig().WithPath(path))
		cmd.SetArgs([]string{"--skip-github"})
		err := cmd.Execute()
		var exitError *exec.ExitError
		require.ErrorAs(t, err, &exitError)
		require.Equal(t, 1, exitError.ExitCode())
	})

	t.Run("case-4", func(t *testing.T) {
		// No dependencies to update, and go mod tidy -e skips the missing import
		// 没有要更新的依赖，go mod tidy -e 越过缺失的导入包
		path := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.26.0\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(path, "app.go"), []byte("package app\nimport _ \"example.invalid/missing\"\n"), 0600))
		cmd := NewUpdateCmd(osexec.NewCommandConfig().WithPath(path))
		cmd.SetArgs([]string{})
		require.NoError(t, cmd.Execute())
	})

	t.Run("case-5", func(t *testing.T) {
		// -D and -E cannot be used at once
		// -D 和 -E 不能同时使用
		cmd := NewUpdateCmd(osexec.NewCommandConfig().WithPath(t.TempDir()))
		cmd.SetArgs([]string{"-D", "-E"})
		cmd.SilenceUsage = true
		require.EqualError(t, cmd.Execute(), "if any flags in the group [D E] are set none of the others can be; [D E] were all set")
	})
}
