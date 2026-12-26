package imports

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/require"
)

func TestDumpImportReusesExistingExportAndFiltersDates(t *testing.T) {
	previousConfig := config.Get()
	config.Set(config.Empty())
	t.Cleanup(func() { config.Set(previousConfig) })

	previousTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previousTransport })
	http.DefaultTransport = testTransport(func(req *http.Request) (*http.Response, error) {
		status := http.StatusOK
		var body string
		switch {
		case req.Method == http.MethodPost:
			status = http.StatusBadRequest
			body = `{"error":"Wait for your current export to expire before creating another."}`
		case strings.HasSuffix(req.URL.Path, config.WakatimeApiDataDumpUrl):
			body = `{"data":[{"type":"heartbeats","status":"Completed","download_url":"https://fixture.example/export"}]}`
		case req.URL.Path == "/export":
			body = `{"days":[{"heartbeats":[{"time":1727863200,"entity":"inside.go","type":"file"},{"time":1727866800,"entity":"outside.go","type":"file"}]}]}`
		default:
			body = `{"data":[],"total_pages":1}`
		}
		return &http.Response{
			Request: req, StatusCode: status, Body: io.NopCloser(strings.NewReader(body)),
			Header: http.Header{"Content-Type": {"application/json"}},
		}, nil
	})

	begin := time.Unix(1727863200, 0)
	stream, err := NewWakatimeDumpImporter("fixture").Import(&models.User{ID: "dump-user"}, begin, begin.Add(time.Minute))
	require.NoError(t, err)
	select {
	case heartbeat := <-stream:
		require.NotNil(t, heartbeat)
		require.Equal(t, "inside.go", heartbeat.Entity)
		require.Equal(t, "dump-user", heartbeat.UserID)
	case <-time.After(15 * time.Second):
		t.Fatal("import did not produce a heartbeat")
	}
	select {
	case _, ok := <-stream:
		require.False(t, ok)
	case <-time.After(3 * time.Second):
		t.Fatal("import did not close")
	}
}
