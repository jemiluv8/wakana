package cmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var wakanaCommands = []string{
	"generate-leaderboards",
	"migrate",
	"migrate-jobs",
	"regenerate-summaries",
	"send-weekly-reports",
	"serve",
	"start-jobs",
}

func TestCommandHelp(t *testing.T) {
	dir := t.TempDir()
	output, err := runCommand(t, dir)
	require.NoError(t, err, "%s", output)
	for _, name := range wakanaCommands {
		require.Contains(t, output, name)
		t.Run(name, func(t *testing.T) {
			output, err := runCommand(t, dir, name, "--help")
			require.NoError(t, err, "%s", output)
			require.Contains(t, output, "wakana "+name)
			require.Contains(t, output, "--config")
			if name == "migrate" {
				require.Contains(t, output, "--all")
			}
		})
	}
}

func TestCommandErrors(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "invalid-database.yml")
	require.NoError(t, os.WriteFile(configPath, []byte(`env: production
db:
  DSN: "postgres://%"
`), 0600))

	t.Run("unknown command", func(t *testing.T) {
		output, err := runCommand(t, dir, "does-not-exist")
		requireCommandFailure(t, output, err, "unknown command")
	})

	t.Run("unknown flag", func(t *testing.T) {
		output, err := runCommand(t, dir, "serve", "--does-not-exist")
		requireCommandFailure(t, output, err, "unknown flag")
	})

	for _, name := range wakanaCommands {
		t.Run(name, func(t *testing.T) {
			output, err := runCommand(t, dir, name, "--config", configPath)
			message := "could not connect to database"
			switch name {
			case "migrate":
				message = "connect to database"
			case "migrate-jobs":
				message = "run River migrations"
			}
			requireCommandFailure(t, output, err, message)
		})
	}

	t.Run("leaderboards disabled", func(t *testing.T) {
		configPath := filepath.Join(dir, "leaderboards-disabled.yml")
		require.NoError(t, os.WriteFile(configPath, []byte(`env: production
app:
  leaderboard_enabled: false
`), 0600))
		output, err := runCommand(t, dir, "generate-leaderboards", "--config", configPath)
		requireCommandFailure(t, output, err, "Leaderboards are disabled")
	})
}

func requireCommandFailure(t *testing.T, output string, err error, message string) {
	t.Helper()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, "%s", output)
	require.Equal(t, 1, exitErr.ExitCode(), "%s", output)
	require.Contains(t, output, message)
}

func runCommand(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	binary, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, binary, append([]string{"-test.run=^TestWakanaCommandProcess$", "--"}, args...)...)
	process.Dir = dir
	process.Env = []string{"WAKANA_TEST_COMMAND=1", "TZ=UTC"}
	output, err := process.CombinedOutput()
	return string(output), err
}

func TestWakanaCommandProcess(t *testing.T) {
	if os.Getenv("WAKANA_TEST_COMMAND") != "1" {
		return
	}
	separator := slices.Index(os.Args, "--")
	require.NotEqual(t, -1, separator)
	rootCmd.SetArgs(os.Args[separator+1:])
	Execute()
}
