package v1

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/muety/wakapi/models"
)

type HeartbeatsViewModel struct {
	Data []*HeartbeatEntry `json:"data"`
}

type HeartbeatResponseViewModel struct {
	Responses [][]interface{} `json:"responses"`
}

type HeartbeatResponseData struct {
	// response data actually looks like this: https://pastr.de/p/nyf6kj2e6843fbw4xkj4h4pj
	// however, for simplicity, we only implement the top-level fields (and the status code at index 1) and leave them empty
	// neither cli, now the browser plugin require these fields to hold any actual content, see:
	// - https://github.com/wakatime/wakatime-cli/blob/660b2b9702f3bc598e96cb8b8e9f459a6c2928c3/pkg/api/heartbeat.go#L152
	// - https://github.com/wakatime/wakatime-cli/blob/660b2b9702f3bc598e96cb8b8e9f459a6c2928c3/cmd/heartbeat/heartbeat.go#L151
	// - https://github.com/wakatime/browser-wakatime/blob/77d0963d93552756f52e72ed57f0d2f6f7d6239f/src/core/WakaTimeCore.ts#L208
	Data  interface{} `json:"data"`
	Error interface{} `json:"error"`
}

// Incomplete, for now, only the subset of fields is implemented
// that is actually required for the import

type HeartbeatEntry struct {
	Id                  string      `json:"id"`
	Branch              string      `json:"branch"`
	Category            string      `json:"category"`
	Entity              string      `json:"entity"`
	IsWrite             bool        `json:"is_write"`
	HumanLineChanges    *int32      `json:"human_line_changes,omitempty"`
	AILineChanges       *int32      `json:"ai_line_changes,omitempty"`
	AISession           *string     `json:"ai_session,omitempty"`
	AISubscriptionPlan  *string     `json:"ai_subscription_plan,omitempty"`
	AIInputTokens       *int64      `json:"ai_input_tokens,omitempty"`
	AICachedInputTokens *int64      `json:"ai_cached_input_tokens,omitempty"`
	AIOutputTokens      *int64      `json:"ai_output_tokens,omitempty"`
	AIPromptLength      *int64      `json:"ai_prompt_length,omitempty"`
	Language            string      `json:"language"`
	Project             string      `json:"project"`
	Time                json.Number `json:"time"`
	Type                string      `json:"type"`
	UserId              string      `json:"user_id"`
	MachineNameId       string      `json:"machine_name_id"`
	UserAgentId         string      `json:"user_agent_id"`
	CreatedAt           time.Time   `json:"created_at"`
}

func HeartbeatsToCompat(entries []*models.Heartbeat) []*HeartbeatEntry {
	out := make([]*HeartbeatEntry, len(entries))
	for i := 0; i < len(entries); i++ {
		entry := entries[i]
		out[i] = &HeartbeatEntry{
			Id:                  strconv.FormatUint(entry.ID, 10),
			Branch:              entry.Branch,
			Category:            entry.ActivityCategory(),
			Entity:              entry.Entity,
			IsWrite:             entry.IsWrite,
			HumanLineChanges:    entry.HumanLineChanges,
			AILineChanges:       entry.AILineChanges,
			AISession:           entry.AISession,
			AISubscriptionPlan:  entry.AISubscriptionPlan,
			AIInputTokens:       entry.AIInputTokens,
			AICachedInputTokens: entry.AICachedInputTokens,
			AIOutputTokens:      entry.AIOutputTokens,
			AIPromptLength:      entry.AIPromptLength,
			Language:            entry.Language,
			Project:             entry.Project,
			Time:                json.Number(strconv.FormatInt(entry.Time.Unix(), 10)),
			Type:                entry.Type,
			UserId:              entry.UserID,
			MachineNameId:       entry.Machine,
			UserAgentId:         entry.UserAgent,
			CreatedAt:           entry.CreatedAt,
		}
	}
	return out
}
