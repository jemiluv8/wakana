//go:build e2e

package e2e

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func sanitizeActivityCapture(t *testing.T, input []byte) []byte {
	t.Helper()
	aliases := make(map[string]map[string]string)
	alias := func(field, value string) string {
		switch value {
		case "", "<<LAST_PROJECT>>", "<<LAST_BRANCH>>", "<<LAST_LANGUAGE>>":
			return value
		}
		if aliases[field] == nil {
			aliases[field] = make(map[string]string)
		}
		values := aliases[field]
		if values[value] == "" {
			values[value] = fmt.Sprintf("%s-%05d", field, len(values)+1)
		}
		return values[value]
	}

	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	scanner := bufio.NewScanner(bytes.NewReader(input))
	scanner.Buffer(make([]byte, 64*1024), len(input))
	for line := 1; scanner.Scan(); line++ {
		record := bytes.TrimSpace(scanner.Bytes())
		if len(record) == 0 {
			output.WriteByte('\n')
			continue
		}
		var batch []heartbeatInput
		require.NoError(t, json.Unmarshal(record, &batch), "capture line %d", line)
		for _, event := range batch {
			for key, value := range event {
				switch key {
				case "project", "branch", "machine", "ai_session", "ai_subscription_plan":
					event[key] = json.RawMessage(authJSON(t, alias(key, activityFieldString(t, value))))
				case "entity":
					name := alias("entity", activityFieldString(t, value))
					switch activityFieldString(t, event["type"]) {
					case "file":
						name = "/workspace/" + name
					case "domain", "url":
						name += ".example.test"
					}
					event[key] = json.RawMessage(authJSON(t, name))
				case "dependencies":
					var dependencies []string
					require.NoError(t, json.Unmarshal(value, &dependencies), "capture line %d", line)
					for i := range dependencies {
						dependencies[i] = "example.test/" + alias("dependency", dependencies[i])
					}
					event[key] = json.RawMessage(authJSON(t, dependencies))
				case "user_agent":
					// The ingestion path capitalizes parts of the agent. Replace
					// multibyte characters and controls before replay so its
					// byte-indexed capitalization cannot introduce NULs.
					agent := strings.Map(func(r rune) rune {
						if r < ' ' || r > '~' {
							return '_'
						}
						return r
					}, activityFieldString(t, value))
					event[key] = json.RawMessage(authJSON(t, agent))
				case "type", "category", "language", "time", "is_write", "cursorpos", "lineno",
					"lines", "project_root_count", "human_line_changes", "ai_line_changes",
					"ai_input_tokens", "ai_output_tokens", "ai_cached_input_tokens", "ai_prompt_length":
				default:
					delete(event, key)
				}
			}
		}
		require.NoError(t, encoder.Encode(batch), "capture line %d", line)
	}
	require.NoError(t, scanner.Err())
	return output.Bytes()
}

func activityFieldString(t *testing.T, value json.RawMessage) string {
	t.Helper()
	var out string
	require.NoError(t, json.Unmarshal(value, &out))
	return out
}
