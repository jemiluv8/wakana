//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/require"
)

func TestPGliteStartup(t *testing.T) {
	client, db, api := startAPI(t, nil)

	for _, request := range []struct {
		path string
		body string
	}{
		{"/api/v1/auth/signup", `{"email":"smoke@example.test","password":"test-password","password_repeat":"test-password"}`},
		{"/api/v1/auth/login", `{"email":"smoke@example.test","password":"test-password"}`},
	} {
		response, err := client.Post("http://wakana"+request.path, "application/json", strings.NewReader(request.body))
		require.NoError(t, err, "%s", request.path)
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, response.StatusCode, "%s: %s", request.path, body)
		require.Empty(t, response.Cookies(), "%s", request.path)
	}

	waitFor(t, api, "River's startup weekly report job", func(ctx context.Context) error {
		var state string
		err := db.QueryRow(ctx, `SELECT state::text FROM river_job WHERE kind = 'weekly_reports' ORDER BY id DESC LIMIT 1`).Scan(&state)
		if err != nil {
			return err
		}
		if state != "completed" {
			return fmt.Errorf("weekly_reports job state is %q", state)
		}
		return nil
	})
}

func startAPI(t *testing.T, smtpAddr *net.TCPAddr, extraEnv ...string) (*http.Client, *pgx.Conn, *process) {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "wakana")
	buildArgs := []string{"build", "-o", binary}
	appEnv := append([]string{"TZ=UTC"}, extraEnv...)
	coverageDir := os.Getenv("WAKANA_E2E_COVERAGE_DIR")
	if coverageDir != "" {
		absoluteDir, err := filepath.Abs(coverageDir)
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(absoluteDir, 0755))
		buildArgs = append(buildArgs, "-cover", "-covermode=atomic", "-tags=e2e_coverage")
		appEnv = append(appEnv, "GOCOVERDIR="+absoluteDir)
	}

	started := time.Now()
	build := exec.Command("go", append(buildArgs, ".")...)
	build.Dir = "../.."
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)
	t.Logf("API binary built in %s", time.Since(started).Round(time.Millisecond))

	started = time.Now()
	readyFile := filepath.Join(dir, "pg-ready")
	pglite := startProcess(t, dir, "pglite", exec.Command("node", "pglite.mjs", readyFile))

	var dbHost, dbPort string
	waitFor(t, pglite, "PGlite listener", func(_ context.Context) error {
		address, err := os.ReadFile(readyFile)
		if err != nil {
			return err
		}
		dbHost, dbPort, err = net.SplitHostPort(strings.TrimSpace(string(address)))
		return err
	})
	t.Logf("PGlite ready in %s", time.Since(started).Round(time.Millisecond))

	socket := filepath.Join(dir, "api.sock")
	configPath := filepath.Join(dir, "e2e.yml")
	// PGlite multiplexes clients over one session. Simple queries avoid sharing
	// prepared statement and portal state across the API and test connections.
	dsn := fmt.Sprintf("postgres://postgres@%s:%s/postgres?sslmode=disable&default_query_exec_mode=simple_protocol", dbHost, dbPort)
	config := fmt.Sprintf(`env: production
server:
  listen_ipv4: "-"
  listen_ipv6: "-"
  listen_socket: %q
db:
  dialect: postgres
  DSN: %q
  host: %q
  port: %s
  user: postgres
  name: postgres
security:
  allow_signup: true
  password_salt: e2e-only-password-salt
  jwt_secret: e2e-only-jwt-secret
`, socket, dsn, dbHost, dbPort)
	if smtpAddr == nil {
		config += "mail:\n  enabled: false\n"
	} else {
		config += fmt.Sprintf(`mail:
  enabled: true
  provider: smtp
  sender: noreply@example.test
  smtp:
    host: %q
    port: %d
`, smtpAddr.IP.String(), smtpAddr.Port)
	}
	require.NoError(t, os.WriteFile(configPath, []byte(config), 0600))

	for _, command := range [][]string{{"migrate", "--all"}, {"migrate-jobs"}} {
		started := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		cmd := exec.CommandContext(ctx, binary, append(command, "--config", configPath)...)
		cmd.Dir = dir
		cmd.Env = appEnv
		output, err := cmd.CombinedOutput()
		cancel()
		require.NoError(t, err, "%s: %s", command, output)
		t.Logf("%s finished in %s", command, time.Since(started).Round(time.Millisecond))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := pgx.Connect(ctx, dsn)
	cancel()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close(context.Background()) })

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	var schemaExists bool
	err = db.QueryRow(ctx, `SELECT to_regclass('users') IS NOT NULL AND to_regclass('river_job') IS NOT NULL`).Scan(&schemaExists)
	var cutoff string
	cutoffErr := db.QueryRow(ctx, `SELECT value FROM key_string_values WHERE key = $1`, models.SummaryCutoverKey).Scan(&cutoff)
	cancel()
	require.NoError(t, err)
	require.True(t, schemaExists, "expected both application and River tables after running migrations")
	require.NoError(t, cutoffErr)
	require.Equal(t, "0", cutoff, "expected the post-migration to set the cutoff for an empty database")

	started = time.Now()
	serve := exec.Command(binary, "serve", "--config", configPath)
	serve.Dir = dir
	serve.Env = appEnv
	api := startProcess(t, dir, "serve", serve)
	if coverageDir != "" {
		t.Cleanup(func() {
			require.NoError(t, serve.Process.Signal(os.Interrupt))
			select {
			case <-api.done:
				require.NoError(t, api.err, "stop coverage-instrumented API")
			case <-time.After(5 * time.Second):
				t.Error("timed out waiting for the API to write coverage and exit")
			}
		})
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}

	waitFor(t, api, "API health", func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://wakana/api/v1/health", nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		var health struct {
			DatabaseStatus int `json:"database_status"`
		}
		if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
			return err
		}
		if response.StatusCode != http.StatusOK || health.DatabaseStatus != 1 {
			return fmt.Errorf("HTTP %d, database_status %d", response.StatusCode, health.DatabaseStatus)
		}
		return nil
	})
	t.Logf("API ready in %s", time.Since(started).Round(time.Millisecond))

	return client, db, api
}

type process struct {
	done chan struct{}
	err  error
}

func startProcess(t *testing.T, dir, name string, cmd *exec.Cmd) *process {
	t.Helper()
	logPath := filepath.Join(dir, name+".log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	defer logFile.Close()
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	require.NoError(t, cmd.Start(), "start %s", name)

	p := &process{done: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-p.done
		if t.Failed() {
			output, _ := os.ReadFile(logPath)
			t.Logf("%s output:\n%s", name, output)
		}
	})
	return p
}

func waitFor(t *testing.T, p *process, description string, check func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		err := check(ctx)
		if err == nil {
			return
		}
		select {
		case <-p.done:
			t.Fatalf("process exited while waiting for %s: %v", description, p.err)
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %s: %v", description, err)
		case <-ticker.C:
		}
	}
}
