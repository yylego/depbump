package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCommandFailure checks the executable exit status on an invalid command.
// TestCommandFailure 验证无效命令的进程退出状态。
func TestCommandFailure(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "depbump")
	build := exec.Command("go", "build", "-o", bin, ".")
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.com/app\ngo 1.25.0\n"), 0600))
	cmd := exec.Command(bin, "unknown")
	cmd.Dir = path
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, 1, exit.ExitCode())
	require.Equal(t, "unknown command \"unknown\" for \"depbump\"\n", stderr.String())
}
