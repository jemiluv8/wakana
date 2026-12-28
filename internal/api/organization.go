package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/models"
	v1 "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/muety/wakapi/services"
	"gorm.io/gorm"
)

var organizationSlug = regexp.MustCompile("^[a-z0-9]{3,255}$")

type organizationDetails struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func decodeOrganizationRequest(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target) == nil && decoder.Decode(new(any)) == io.EOF
}

func readOrganization(w http.ResponseWriter, r *http.Request, details *organizationDetails, target any) bool {
	if decodeOrganizationRequest(w, r, target) {
		details.Name = strings.TrimSpace(details.Name)
		n := utf8.RuneCountInString(details.Name)
		if n >= 3 && n <= 255 && utf8.RuneCountInString(details.Description) <= 1000 {
			return true
		}
	}
	helpers.RespondJSON(w, r, 400, StandardResponse{Error: "invalid organization details"})
	return false
}

func (a *APIv1) organizations(r *http.Request) *services.OrganizationService {
	return services.NewOrganizationService(a.db.WithContext(r.Context()), helpers.ExtractUser(r).ID)
}

func organizationResponse(w http.ResponseWriter, r *http.Request, status int, data any, err error) {
	if err != nil {
		message := err.Error()
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			status, message = 404, "organization not found"
		case errors.Is(err, services.ErrInvalidInvitation), errors.Is(err, services.ErrInvitationRecipient):
			status = 404
		case errors.Is(err, services.ErrInvitationDelivery):
			status = 502
		case errors.Is(err, services.ErrOrganizationSlugTaken), errors.Is(err, services.ErrInvitationConflict):
			status = 409
		case errors.Is(err, services.ErrOrganizationSlugInvalid):
			status, message = 400, "organization name must contain letters or numbers"
		case errors.Is(err, services.ErrOrganizationTimezoneInvalid), errors.Is(err, services.ErrOrganizationSummaryDates), errors.Is(err, services.ErrOrganizationSummaryRange):
			status = 400
		case errors.Is(err, services.ErrOrganizationOwnerRequired), errors.Is(err, services.ErrInvitationManagerRequired), errors.Is(err, services.ErrOrganizationSupervisorRequired):
			status = 403
		default:
			config.Log().Request(r).Error("organization operation failed", "error", err)
			status, message = 500, "organization operation failed"
		}
		helpers.RespondJSON(w, r, status, StandardResponse{Error: message})
		return
	}
	if status == 204 {
		w.WriteHeader(status)
		return
	}
	helpers.RespondJSON(w, r, status, StandardResponse{Data: data})
}

func (a *APIv1) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var input struct {
		organizationDetails
		Slug string `json:"slug"`
	}
	if !readOrganization(w, r, &input.organizationDetails, &input) {
		return
	}
	slug := strings.ToLower(strings.TrimSpace(input.Slug))
	if slug != "" && !organizationSlug.MatchString(slug) {
		helpers.RespondJSON(w, r, 400, StandardResponse{Error: "slug must contain 3 to 255 letters or digits"})
		return
	}
	org, err := a.organizations(r).Create(input.Name, slug, input.Description)
	organizationResponse(w, r, 201, org, err)
}

func (a *APIv1) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	orgs, err := a.organizations(r).List()
	organizationResponse(w, r, 200, orgs, err)
}

func (a *APIv1) GetOrganization(w http.ResponseWriter, r *http.Request) {
	org, err := a.organizations(r).Get(chi.URLParam(r, "slug"))
	organizationResponse(w, r, 200, org, err)
}

func (a *APIv1) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	var input organizationDetails
	if !readOrganization(w, r, &input, &input) {
		return
	}
	org, err := a.organizations(r).Update(chi.URLParam(r, "slug"), input.Name, input.Description)
	organizationResponse(w, r, 200, org, err)
}

func (a *APIv1) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	err := a.organizations(r).Delete(chi.URLParam(r, "slug"))
	organizationResponse(w, r, 204, nil, err)
}

func invitationRateLimit() func(http.Handler) http.Handler {
	limiter := httprate.NewRateLimiter(10, time.Minute)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.OnLimit(w, r, helpers.ExtractUser(r).ID) {
				next.ServeHTTP(w, r)
			}
		})
	}
}

func (a *APIv1) ListOrganizationInvitations(w http.ResponseWriter, r *http.Request) {
	invitations, err := a.organizations(r).Invitations(chi.URLParam(r, "slug"))
	organizationResponse(w, r, 200, invitations, err)
}

func (a *APIv1) ResendOrganizationInvitation(w http.ResponseWriter, r *http.Request) {
	err := a.organizations(r).ResendInvitation(chi.URLParam(r, "slug"), chi.URLParam(r, "invitationID"), a.mailService)
	organizationResponse(w, r, 200, map[string]string{"status": "pending"}, err)
}

func (a *APIv1) InviteOrganizationMember(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}
	if !decodeOrganizationRequest(w, r, &input) {
		helpers.RespondJSON(w, r, 400, StandardResponse{Error: "invalid invitation request"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 255 || !models.ValidateIsValidEmail(email) {
		helpers.RespondJSON(w, r, 400, StandardResponse{Error: "invalid email"})
		return
	}
	err := a.organizations(r).Invite(chi.URLParam(r, "slug"), email, a.mailService)
	organizationResponse(w, r, 201, map[string]string{"status": "pending"}, err)
}

func invitationInput(w http.ResponseWriter, r *http.Request) string {
	var input struct {
		Token string `json:"token"`
	}
	if !decodeOrganizationRequest(w, r, &input) || len(input.Token) != 64 {
		helpers.RespondJSON(w, r, 400, StandardResponse{Error: "invalid invitation token"})
		return ""
	}
	return input.Token
}
func (a *APIv1) OrganizationMembers(w http.ResponseWriter, r *http.Request) {
	members, err := a.organizations(r).Members(chi.URLParam(r, "slug"))
	organizationResponse(w, r, 200, members, err)
}
func (a *APIv1) PreviewOrganizationInvitation(w http.ResponseWriter, r *http.Request) {
	if token := invitationInput(w, r); token != "" {
		preview, err := a.organizations(r).PreviewInvitation(chi.URLParam(r, "slug"), token)
		organizationResponse(w, r, 200, preview, err)
	}
}
func (a *APIv1) RejectOrganizationInvitation(w http.ResponseWriter, r *http.Request) {
	if token := invitationInput(w, r); token != "" {
		err := a.organizations(r).RejectInvitation(chi.URLParam(r, "slug"), token)
		organizationResponse(w, r, 204, nil, err)
	}
}
func (a *APIv1) AcceptOrganizationInvitation(w http.ResponseWriter, r *http.Request) {
	token := invitationInput(w, r)
	if token == "" {
		return
	}
	org, err := a.organizations(r).AcceptInvitation(chi.URLParam(r, "slug"), token)
	organizationResponse(w, r, 200, org, err)
}

func (a *APIv1) UpdateOrganizationTimezone(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Timezone string `json:"timezone"`
	}
	if !decodeOrganizationRequest(w, r, &input) {
		helpers.RespondJSON(w, r, 400, StandardResponse{Error: "invalid time zone request"})
		return
	}
	err := a.organizations(r).UpdateTimezone(chi.URLParam(r, "slug"), strings.TrimSpace(input.Timezone))
	organizationResponse(w, r, 204, nil, err)
}

func (a *APIv1) GetOrganizationSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	query := r.URL.Query()
	result, err := a.organizations(r).Summary(chi.URLParam(r, "slug"), query.Get("start"), query.Get("end"), time.Now(), a.services.Summary())
	organizationResponse(w, r, 200, result, err)
}

func (a *APIv1) GetOrganizationMemberSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	org, member, err := a.organizations(r).MemberForReporting(chi.URLParam(r, "slug"), chi.URLParam(r, "memberId"))
	if err != nil {
		organizationResponse(w, r, 200, nil, err)
		return
	}
	query := r.URL.Query()
	from, to, err := org.ReportingRange(query.Get("start"), query.Get("end"), time.Now())
	if err != nil {
		organizationResponse(w, r, 200, nil, err)
		return
	}
	summaries, err := a.dashboardSummaries(r, &member, from, to)
	if err != nil {
		organizationResponse(w, r, 200, nil, err)
		return
	}
	lines, err := services.DailyLineChanges(a.db.WithContext(r.Context()), member.ID, from, to, query.Get("project"))
	if err != nil {
		organizationResponse(w, r, 200, nil, err)
		return
	}
	name := strings.TrimSpace(member.Name)
	if name == "" {
		name = strings.TrimSpace(member.Username)
	}
	if name == "" {
		name = "Member"
	}
	organizationResponse(w, r, 200, struct {
		Name             string                          `json:"name"`
		Start            string                          `json:"start"`
		End              string                          `json:"end"`
		Timezone         string                          `json:"timezone"`
		Summaries        *v1.SummariesViewModel          `json:"summaries"`
		DailyLineChanges map[string]services.LineChanges `json:"daily_line_changes"`
	}{name, from.Format(time.DateOnly), to.Add(-time.Nanosecond).Format(time.DateOnly), org.Timezone, summaries, lines}, nil)
}

func (a *APIv1) GetOrganizationMemberDurations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	org, member, err := a.organizations(r).MemberForReporting(chi.URLParam(r, "slug"), chi.URLParam(r, "memberId"))
	if err != nil {
		organizationResponse(w, r, 200, nil, err)
		return
	}
	a.durationsForUser(w, r, &member, false, org.Timezone)
}
