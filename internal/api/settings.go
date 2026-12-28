package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/internal/jobs"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services"
	"github.com/muety/wakapi/utils"
	"gorm.io/gorm"
)

type actionResult struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message,omitempty"`
	Error   string                 `json:"error,omitempty"`
	Values  map[string]interface{} `json:"values,omitempty"`
}

type WakatimeSettingsPayload struct {
	ApiKey string `json:"api_key"`
	ApiUrl string `json:"api_url"`
}

type SettingsPayload struct {
	Action string `json:"action"`
	WakatimeSettingsPayload
}

func (a *APIv1) UpdateWakatimeSettings(w http.ResponseWriter, r *http.Request) {
	user := middlewares.GetPrincipal(r)

	var reqBody = &SettingsPayload{}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		a.respondWithError(w, r, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if reqBody.Action != "toggle_wakatime" {
		a.respondWithError(w, r, http.StatusBadRequest, "Unknown action")
		return
	}

	result := a.actionSetWakatimeApiKey(reqBody, user)
	if result.Code != -1 {
		helpers.RespondJSON(w, r, result.Code, result)
	}
}

func (a *APIv1) SaveProfile(w http.ResponseWriter, r *http.Request) {
	user := middlewares.GetPrincipal(r)

	var request struct {
		models.Profile
		Location         *string `json:"location"`
		ShareDataMaxDays *int    `json:"share_data_max_days"`
		ShareLanguages   *bool   `json:"share_languages"`
		ShareEditors     *bool   `json:"share_editors"`
		ShareOSs         *bool   `json:"share_oss"`
		ShareProjects    *bool   `json:"share_projects"`
		ShowEmail        *bool   `json:"show_email_in_public"`
		Hireable         *bool   `json:"hireable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		a.respondWithError(w, r, http.StatusBadRequest, "Invalid request payload")
		return
	}

	updates := make(map[string]any)
	if request.Location != nil {
		location := strings.TrimSpace(*request.Location)
		if !models.IsReportingTimezone(location) {
			a.respondWithError(w, r, http.StatusBadRequest, "Use an IANA time zone such as UTC or Africa/Accra")
			return
		}
		updates["location"] = location
	}
	if days := request.ShareDataMaxDays; days != nil {
		if *days < 0 || *days > maxPublicProfileDays {
			a.respondWithError(w, r, http.StatusBadRequest, "Invalid public activity range")
			return
		}
		updates["share_data_max_days"] = *days
	}
	for column, value := range map[string]*bool{
		"share_languages":      request.ShareLanguages,
		"share_editors":        request.ShareEditors,
		"share_oss":            request.ShareOSs,
		"share_projects":       request.ShareProjects,
		"show_email_in_public": request.ShowEmail,
		"hireable":             request.Hireable,
	} {
		if value != nil {
			updates[column] = *value
		}
	}

	err := a.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Updates(&request.Profile).Error; err != nil {
			return err
		}
		if len(updates) > 0 {
			return tx.Model(&models.User{}).Where("id = ?", user.ID).Updates(updates).Error
		}
		return nil
	})
	if err != nil {
		a.respondWithError(w, r, http.StatusBadRequest, "Could not save profile")
		return
	}
	a.services.Users().FlushCache()
	a.GetProfile(w, r)
}

func (a *APIv1) InitializeReportingTimezone(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Timezone string `json:"timezone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !models.IsReportingTimezone(request.Timezone) {
		a.respondWithError(w, r, http.StatusBadRequest, "Use an IANA time zone such as UTC or Africa/Accra")
		return
	}
	user := *middlewares.GetPrincipal(r)
	if err := services.InitializeUserTimezone(a.db.WithContext(r.Context()), &user, request.Timezone); err != nil {
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not save reporting time zone")
		return
	}
	a.services.Users().FlushUserCache(user.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *APIv1) GetProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var user models.User
	if err := a.db.WithContext(r.Context()).First(&user, "id = ?", middlewares.GetPrincipal(r).ID).Error; err != nil {
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load profile")
		return
	}
	helpers.RespondJSON(w, r, http.StatusOK, struct {
		models.User
		ShareDataMaxDays int  `json:"share_data_max_days"`
		ShareLanguages   bool `json:"share_languages"`
		ShareEditors     bool `json:"share_editors"`
		ShareOSs         bool `json:"share_oss"`
		ShareProjects    bool `json:"share_projects"`
	}{user, user.ShareDataMaxDays, user.ShareLanguages, user.ShareEditors, user.ShareOSs, user.ShareProjects})
}

func (a *APIv1) SendReport(w http.ResponseWriter, r *http.Request) {
	user := middlewares.GetPrincipal(r)
	err := a.services.Report().SendReport(user, true)
	helpers.RespondJSON(w, r, 200, map[string]any{
		"success": err == nil,
		"message": "report sent",
	})
}

func (a *APIv1) actionSetWakatimeApiKey(wakatimeSettings *SettingsPayload, user *models.User) actionResult {
	if wakatimeSettings.ApiKey == "" {
		return actionResult{http.StatusBadRequest, "", "invalid input: no or invalid api key", nil}
	}

	if !a.validateWakatimeKey(wakatimeSettings.ApiKey, wakatimeSettings.ApiUrl) {
		return actionResult{http.StatusBadRequest, "", "invalid input: failed to validate api key against wakatime server", nil}
	}

	if _, err := a.services.Users().SetWakatimeApiCredentials(user, wakatimeSettings.ApiKey, wakatimeSettings.ApiUrl); err != nil {
		return actionResult{http.StatusInternalServerError, "", config.ErrInternalServerError, nil}
	}

	return actionResult{http.StatusOK, "Wakatime API key set", "", nil}
}

func (a *APIv1) respondWithError(w http.ResponseWriter, r *http.Request, code int, message string) {
	helpers.RespondJSON(w, r, code, map[string]string{"error": message})
}

func (a *APIv1) validateWakatimeKey(apiKey string, baseUrl string) bool {
	if baseUrl == "" {
		baseUrl = config.WakatimeApiUrl
	}

	headers := http.Header{
		"Accept": []string{"application/json"},
		"Authorization": []string{
			fmt.Sprintf("Basic %s", base64.StdEncoding.EncodeToString([]byte(apiKey))),
		},
	}

	request, err := http.NewRequest(
		http.MethodGet,
		baseUrl+config.WakatimeApiUserUrl,
		nil,
	)
	if err != nil {
		return false
	}

	request.Header = headers

	if _, err = utils.RaiseForStatus(a.httpClient.Do(request)); err != nil {
		return false
	}

	return true
}

func (a *APIv1) RegenerateSummaries(w http.ResponseWriter, r *http.Request) {
	user := middlewares.GetPrincipal(r)

	if err := a.enqueueSummaryRegeneration(r.Context(), user.ID); err != nil {
		config.Log().Request(r).Error("failed to queue summary regeneration", "userID", user.ID, "error", err)
		helpers.RespondJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "Could not queue summary regeneration"})
		return
	}

	message := "Summary regeneration has been queued. Check back in a few minutes."
	helpers.RespondJSON(w, r, http.StatusAccepted, map[string]string{"message": message})
}

func (a *APIv1) enqueueSummaryRegeneration(ctx context.Context, userID string) error {
	opts := jobs.UniqueActive(true)
	opts.Queue = jobs.AggregationQueue
	_, err := a.river.Insert(ctx, RegenerateSummaryArgs{UserID: userID}, opts)
	return err
}

func (a *APIv1) RegenerateAllUserSummaries(ctx context.Context) error {
	users, err := a.services.Users().GetAll()
	if err != nil {
		return fmt.Errorf("get users for summary regeneration: %w", err)
	}

	var enqueueErr error
	for _, user := range users {
		if user.Email == "" {
			continue
		}
		if err := a.enqueueSummaryRegeneration(ctx, user.ID); err != nil {
			enqueueErr = errors.Join(enqueueErr, fmt.Errorf("queue summary regeneration for %s: %w", user.ID, err))
		}
	}
	return enqueueErr
}
