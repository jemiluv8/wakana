package models

import (
	"fmt"
	"strings"
	"time"

	"log/slog"

	"github.com/duke-git/lancet/v2/strutil"
	"github.com/mitchellh/hashstructure/v2"
)

type Heartbeat struct {
	ID               uint64 `json:"-" gorm:"primary_key" hash:"ignore"`
	User             *User  `json:"-" gorm:"not null; constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" hash:"ignore"`
	UserID           string `json:"-" gorm:"not null; index:idx_time_user; index:idx_user_project"` // idx_user_project is for quickly fetching a user's project list (settings page)
	Entity           string `json:"entity" gorm:"not null"`
	Type             string `json:"type" gorm:"size:255"`
	Category         string `json:"category" gorm:"size:255"`
	Project          string `json:"project" gorm:"index:idx_project; index:idx_user_project"`
	Branch           string `json:"branch" gorm:"index:idx_branch"`
	Language         string `json:"language" gorm:"index:idx_language"`
	IsWrite          bool   `json:"is_write"`
	HumanLineChanges *int32 `json:"human_line_changes,omitempty" gorm:"comment:Signed human line changes including recorded counts from before AI attribution. NULL means no count was supplied." hash:"ignore"`
	AILineChanges    *int32 `json:"ai_line_changes,omitempty" gorm:"comment:Signed AI line changes explicitly supplied by the source. NULL means no count was supplied." hash:"ignore"`
	// Optional AI metadata is stored as supplied by the source.
	AISession           *string   `json:"ai_session,omitempty" hash:"ignore"`
	AISubscriptionPlan  *string   `json:"ai_subscription_plan,omitempty" hash:"ignore"`
	AIInputTokens       *int64    `json:"ai_input_tokens,omitempty" hash:"ignore"`
	AICachedInputTokens *int64    `json:"ai_cached_input_tokens,omitempty" hash:"ignore"`
	AIOutputTokens      *int64    `json:"ai_output_tokens,omitempty" hash:"ignore"`
	AIPromptLength      *int64    `json:"ai_prompt_length,omitempty" hash:"ignore"`
	Editor              string    `json:"editor" gorm:"index:idx_editor" hash:"ignore"`                     // ignored because editor might be parsed differently by wakatime
	OperatingSystem     string    `json:"operating_system" gorm:"index:idx_operating_system" hash:"ignore"` // ignored because os might be parsed differently by wakatime
	Machine             string    `json:"machine" gorm:"index:idx_machine" hash:"ignore"`                   // ignored because wakatime api doesn't return machines currently
	UserAgent           string    `json:"user_agent" hash:"ignore" gorm:"type:varchar(255)"`
	Time                time.Time `json:"time" gorm:"type:timestamptz(3); index:idx_time; index:idx_time_user" swaggertype:"primitive,number"`
	Hash                string    `json:"-" gorm:"type:varchar(17); uniqueIndex" hash:"ignore"`
	Origin              string    `json:"-" hash:"ignore" gorm:"type:varchar(255)"`
	OriginId            string    `json:"-" hash:"ignore" gorm:"type:varchar(255)"`
	CreatedAt           time.Time `json:"created_at" gorm:"type:timestamptz(3)" swaggertype:"primitive,number" hash:"ignore"`
}

func (h *Heartbeat) Valid() bool {
	return h.User != nil && h.UserID != "" && h.User.ID == h.UserID && !h.Time.IsZero()
}

func (h *Heartbeat) Timely(maxAge time.Duration) bool {
	now := time.Now()
	return now.Sub(h.Time) <= maxAge && h.Time.Sub(now) < 1*time.Hour
}

func (h *Heartbeat) Sanitize() *Heartbeat {
	h.OperatingSystem = strutil.Capitalize(h.OperatingSystem)
	h.Editor = strutil.Capitalize(h.Editor)
	return h
}

func (h *Heartbeat) Augment(languageMappings map[string]string) {
	maxPrec := -1 // precision / mapping complexity -> more concrete ones shall take precedence
	for ending, value := range languageMappings {
		if ok, prec := strings.HasSuffix(h.Entity, "."+ending), strings.Count(ending, "."); ok && prec > maxPrec {
			h.Language = value
			maxPrec = prec
		}
	}
}

// ActivityCategory resolves omitted categories when reading both new and stored heartbeats.
func (h *Heartbeat) ActivityCategory() string {
	if category := strings.ToLower(strings.TrimSpace(h.Category)); category != "" {
		return category
	}

	switch strings.ToLower(h.Type) {
	case "file", "app":
		return "coding"
	case "url", "domain":
		return "browsing"
	default:
		return ""
	}
}

func (h *Heartbeat) GetKey(t uint8) (key string) {
	switch t {
	case SummaryProject:
		key = h.Project
	case SummaryEditor:
		key = h.Editor
	case SummaryLanguage:
		key = h.Language
	case SummaryOS:
		key = h.OperatingSystem
	case SummaryMachine:
		key = h.Machine
	case SummaryBranch:
		key = h.Branch
	case SummaryEntity:
		key = h.Entity
	case SummaryCategory:
		key = h.ActivityCategory()
	}

	if key == "" {
		key = UnknownSummaryKey
	}

	return key
}

func (h *Heartbeat) IsPlaceholderBranch() bool {
	return h.Branch == "<<LAST_BRANCH>>"
}

func (h *Heartbeat) IsPlaceholderProject() bool {
	return h.Project == "<<LAST_PROJECT>>"
}

func (h *Heartbeat) IsPlaceholderLanguage() bool {
	return h.Language == "<<LAST_LANGUAGE>>"
}

func (h *Heartbeat) HasPlaceholder() bool {
	return h.IsPlaceholderBranch() || h.IsPlaceholderProject() || h.IsPlaceholderLanguage()
}

func (h *Heartbeat) ClearPlaceholders() {
	if h.IsPlaceholderBranch() {
		h.Branch = ""
	}
	if h.IsPlaceholderProject() {
		h.Project = ""
	}
	if h.IsPlaceholderLanguage() {
		h.Language = ""
	}
}

func (h *Heartbeat) String() string {
	return fmt.Sprintf(
		"Heartbeat {user=%s, Entity=%s, type=%s, category=%s, project=%s, branch=%s, language=%s, iswrite=%v, editor=%s, os=%s, machine=%s, time=%d}",
		h.UserID,
		h.Entity,
		h.Type,
		h.Category,
		h.Project,
		h.Branch,
		h.Language,
		h.IsWrite,
		h.Editor,
		h.OperatingSystem,
		h.Machine,
		h.Time.UnixNano(),
	)
}

// Hashed normalizes all ingestion paths to the precision stored by timestamptz(3).
func (h *Heartbeat) Hashed() *Heartbeat {
	h.Time = h.Time.UTC().Truncate(time.Millisecond)
	h.CreatedAt = h.CreatedAt.UTC().Truncate(time.Millisecond)
	hash, err := hashstructure.Hash(h, hashstructure.FormatV2, nil)
	if err != nil {
		slog.Error("failed to hash heartbeat", "error", err)
	}
	// The prefix distinguishes new keys from legacy hexadecimal hashes.
	h.Hash = fmt.Sprintf("h%x", hash)
	return h
}

func GetEntityColumn(t uint8) string {
	return []string{
		"project",
		"language",
		"editor",
		"operating_system",
		"machine",
		"label",
		"branch",
	}[t]
}
