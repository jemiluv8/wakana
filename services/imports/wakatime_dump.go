package imports

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	wakatime "github.com/muety/wakapi/models/compat/wakatime/v1"
)

const dumpPollInterval = 10 * time.Second

type WakatimeDumpImporter struct {
	apiKey     string
	httpClient *http.Client
}

func NewWakatimeDumpImporter(apiKey string) *WakatimeDumpImporter {
	return &WakatimeDumpImporter{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *WakatimeDumpImporter) Import(user *models.User, minFrom time.Time, maxTo time.Time) (<-chan *models.Heartbeat, error) {
	ctx := context.Background()
	if err := w.requestDump(ctx); err != nil {
		return nil, err
	}
	return streamHeartbeats(user.ID, func(emit heartbeatSink) error {
		return w.importDump(ctx, user, minFrom, maxTo, emit)
	}), nil
}

func (w *WakatimeDumpImporter) requestDump(ctx context.Context) error {
	url := config.WakatimeApiUrl + config.WakatimeApiDataDumpUrl
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBufferString(`{"type":"heartbeats","email_when_finished":false}`))
	if err != nil {
		return err
	}
	res, err := w.httpClient.Do(w.withHeaders(req))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 400 {
		return nil
	}
	if res.StatusCode == http.StatusBadRequest {
		var data wakatime.DataDumpResultErrorModel
		if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
			return err
		}
		if data.Error == "Wait for your current export to expire before creating another." {
			return nil
		}
	}
	return fmt.Errorf("request WakaTime dump: HTTP %d", res.StatusCode)
}

func (w *WakatimeDumpImporter) importDump(ctx context.Context, user *models.User, minFrom, maxTo time.Time, emit heartbeatSink) error {
	for {
		if err := waitForImport(ctx, dumpPollInterval); err != nil {
			return err
		}
		dump, err := w.checkDump(ctx)
		if err != nil {
			return err
		}
		if dump == nil {
			continue
		}
		if dump.HasFailed {
			return fmt.Errorf("WakaTime reported a failed heartbeat export")
		}
		if dump.Status == "Completed" {
			return w.downloadDump(ctx, dump, user, minFrom, maxTo, emit)
		}
	}
}

func (w *WakatimeDumpImporter) checkDump(ctx context.Context) (*wakatime.DataDumpData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, config.WakatimeApiUrl+config.WakatimeApiDataDumpUrl, nil)
	if err != nil {
		return nil, err
	}
	res, err := w.httpClient.Do(w.withHeaders(req))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("check WakaTime dump: HTTP %d", res.StatusCode)
	}
	var data wakatime.DataDumpViewModel
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, err
	}
	for _, dump := range data.Data {
		if dump != nil && dump.Type == "heartbeats" {
			return dump, nil
		}
	}
	return nil, nil
}

func (w *WakatimeDumpImporter) downloadDump(ctx context.Context, dump *wakatime.DataDumpData, user *models.User, minFrom, maxTo time.Time, emit heartbeatSink) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dump.DownloadUrl, nil)
	if err != nil {
		return err
	}
	res, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		// Download URLs can contain temporary credentials.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("could not download WakaTime dump")
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return fmt.Errorf("download WakaTime dump: HTTP %d", res.StatusCode)
	}
	var data wakatime.JsonExportViewModel
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return err
	}
	userAgents, err := fetchUserAgents(ctx, config.WakatimeApiUrl, w.apiKey)
	if err != nil {
		return err
	}
	machines, err := fetchMachineNames(ctx, config.WakatimeApiUrl, w.apiKey)
	if err != nil {
		return err
	}
	for _, day := range data.Days {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := emitHeartbeats(day.Heartbeats, userAgents, machines, user, minFrom, maxTo, emit); err != nil {
			return err
		}
	}
	return nil
}

func (w *WakatimeDumpImporter) ImportAll(user *models.User) (<-chan *models.Heartbeat, error) {
	return w.Import(user, config.BeginningOfWakatime(), time.Now())
}

func (w *WakatimeDumpImporter) withHeaders(req *http.Request) *http.Request {
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", base64.StdEncoding.EncodeToString([]byte(w.apiKey))))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// WakaTime's dump polling endpoint can return an unexpected EOF on reuse.
	req.Close = true
	return req
}
