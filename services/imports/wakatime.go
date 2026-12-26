package imports

import (
	"context"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	wakatime "github.com/muety/wakapi/models/compat/wakatime/v1"
	"log/slog"
	"strings"
	"time"
)

type WakatimeImporter struct {
	apiKey      string
	forceLegacy bool
}

func NewWakatimeImporter(apiKey string, forceLegacy bool) *WakatimeImporter {
	return &WakatimeImporter{apiKey: apiKey, forceLegacy: forceLegacy}
}

func (w *WakatimeImporter) Import(user *models.User, minFrom time.Time, maxTo time.Time) (<-chan *models.Heartbeat, error) {
	if strings.Contains(user.WakaTimeURL(config.WakatimeApiUrl), "wakatime.com") && !w.forceLegacy {
		return NewWakatimeDumpImporter(w.apiKey).Import(user, minFrom, maxTo)
	}
	return NewWakatimeHeartbeatImporter(w.apiKey).Import(user, minFrom, maxTo)
}

func (w *WakatimeImporter) ImportAll(user *models.User) (<-chan *models.Heartbeat, error) {
	if strings.Contains(user.WakaTimeURL(config.WakatimeApiUrl), "wakatime.com") && !w.forceLegacy {
		return NewWakatimeDumpImporter(w.apiKey).ImportAll(user)
	}
	return NewWakatimeHeartbeatImporter(w.apiKey).ImportAll(user)
}

type heartbeatSink func(*models.Heartbeat) error

// ImportInto fetches heartbeats and waits for the destination to accept them.
// It lets a queue worker persist the results on whichever server claims the job.
func (w *WakatimeImporter) ImportInto(ctx context.Context, user *models.User, minFrom, maxTo time.Time, emit func(*models.Heartbeat) error) error {
	if strings.Contains(user.WakaTimeURL(config.WakatimeApiUrl), "wakatime.com") && !w.forceLegacy {
		dump := NewWakatimeDumpImporter(w.apiKey)
		if err := dump.requestDump(ctx); err != nil {
			return err
		}
		return dump.importDump(ctx, user, minFrom, maxTo, emit)
	}
	return NewWakatimeHeartbeatImporter(w.apiKey).importInto(ctx, user, minFrom, maxTo, emit)
}

func streamHeartbeats(userID string, run func(heartbeatSink) error) <-chan *models.Heartbeat {
	out := make(chan *models.Heartbeat)
	go func() {
		defer close(out)
		if err := run(func(heartbeat *models.Heartbeat) error {
			out <- heartbeat
			return nil
		}); err != nil {
			slog.Error("importing WakaTime heartbeats failed", "userID", userID, "error", err)
		}
	}()
	return out
}

func emitHeartbeats(entries []*wakatime.HeartbeatEntry, userAgents map[string]*wakatime.UserAgentEntry, machines map[string]*wakatime.MachineEntry, user *models.User, minFrom, maxTo time.Time, emit heartbeatSink) error {
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		heartbeat := mapHeartbeat(entry, userAgents, machines, user)
		if heartbeat == nil || heartbeat.Time.Before(minFrom) || heartbeat.Time.After(maxTo) {
			continue
		}
		if err := emit(heartbeat); err != nil {
			return err
		}
	}
	return nil
}

func waitForImport(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
