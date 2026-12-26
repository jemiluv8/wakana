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

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLegacyImportStreamsOnlyRequestedHeartbeats(t *testing.T) {
	previousConfig := config.Get()
	config.Set(config.Empty())
	t.Cleanup(func() { config.Set(previousConfig) })
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = testTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		status := http.StatusOK
		switch r.URL.Path {
		case config.WakatimeApiAllTimeUrl:
			body = `{"data":{"range":{"start_date":"2024-10-02","end_date":"2024-10-02"}}}`
		case config.WakatimeApiHeartbeatsUrl:
			body = `{"data":[{"time":1727863200,"entity":"inside.go","type":"file","project":"sample","ai_session":"session-example","ai_subscription_plan":"plan-example","ai_input_tokens":12000,"ai_cached_input_tokens":0,"ai_output_tokens":670,"ai_prompt_length":4200},{"time":1727866800,"entity":"outside.go","type":"file"}]}`
		default:
			status = http.StatusNotFound
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	user := &models.User{ID: "import-user", WakatimeApiUrl: "https://fixture.example"}
	begin := time.Unix(1727863200, 0)
	stream, err := NewWakatimeHeartbeatImporter("fixture").Import(user, begin, begin.Add(time.Minute))
	require.NoError(t, err)
	select {
	case heartbeat := <-stream:
		require.NotNil(t, heartbeat)
		require.Equal(t, user.ID, heartbeat.UserID)
		require.Equal(t, "inside.go", heartbeat.Entity)
		require.Equal(t, OriginWakatime, heartbeat.Origin)
		require.Equal(t, "session-example", *heartbeat.AISession)
		require.Equal(t, "plan-example", *heartbeat.AISubscriptionPlan)
		require.EqualValues(t, 12000, *heartbeat.AIInputTokens)
		require.EqualValues(t, 0, *heartbeat.AICachedInputTokens)
		require.EqualValues(t, 670, *heartbeat.AIOutputTokens)
		require.EqualValues(t, 4200, *heartbeat.AIPromptLength)
	case <-time.After(3 * time.Second):
		t.Fatal("import did not produce a heartbeat")
	}
	select {
	case _, ok := <-stream:
		require.False(t, ok)
	case <-time.After(3 * time.Second):
		t.Fatal("import did not close")
	}
}
