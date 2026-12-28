package models

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strings"
	"time"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/utils"
)

const (
	DefaultHeartbeatsTimeout = 15 * time.Minute
	MinHeartbeatsTimeout     = 30 * time.Second
	MaxHeartbeatsTimeout     = 15 * time.Minute
)

func init() {
	mailRegex = regexp.MustCompile(MailPattern)
}

type Profile struct {
	ShowEmailInPublic    bool   `json:"show_email_in_public" gorm:"default:false; type:bool"`
	Hireable             bool   `json:"hireable" gorm:"default:false; type:bool"`
	Name                 string `json:"name" gorm:"default:NULL"`
	Username             string `json:"username" gorm:"unique; default:NULL"`
	Bio                  string `json:"bio" gorm:"default:NULL"`
	GithubHandle         string `json:"github_handle" gorm:"default:NULL"`
	TwitterHandle        string `json:"twitter_handle" gorm:"default:NULL"`
	LinkedInHandle       string `json:"linked_in_handle" gorm:"default:NULL"`
	HeartbeatsTimeoutSec int    `json:"heartbeats_timeout_sec" gorm:"default:231"` // https://github.com/muety/wakapi/issues/156
	PublicLeaderboard    bool   `json:"public_leaderboard" gorm:"default:false; type:bool"`
}

type User struct {
	ID                     string     `json:"id" gorm:"primary_key"`
	ApiKey                 string     `json:"-" gorm:"unique; default:NULL"`
	Email                  string     `json:"email" gorm:"index:idx_user_email; size:255"`
	Location               string     `json:"location"`
	CreatedAt              CustomTime `gorm:"default:CURRENT_TIMESTAMP" json:"created_at" swaggertype:"string" format:"date" example:"2006-01-02 15:04:05.000"`
	LastLoggedInAt         CustomTime `gorm:"default:CURRENT_TIMESTAMP" json:"last_logged_in_at" swaggertype:"string" format:"date" example:"2006-01-02 15:04:05.000"`
	ShareDataMaxDays       int        `json:"-"`
	EmailVerified          bool       `json:"email_verified" gorm:"default:false; type:bool"`
	ShareEditors           bool       `json:"-" gorm:"default:false; type:bool"`
	ShareLanguages         bool       `json:"-" gorm:"default:false; type:bool"`
	ShareProjects          bool       `json:"-" gorm:"default:false; type:bool"`
	ShareOSs               bool       `json:"-" gorm:"default:false; type:bool; column:share_oss"`
	ShareMachines          bool       `json:"-" gorm:"default:false; type:bool"`
	ShareLabels            bool       `json:"-" gorm:"default:false; type:bool"`
	IsAdmin                bool       `json:"-" gorm:"default:false; type:bool"` // this is crap. careful with this
	WakatimeApiKey         string     `json:"-"`                                 // for relay middleware and imports
	WakatimeApiUrl         string     `json:"-"`                                 // for relay middleware and imports
	ReportsWeekly          bool       `json:"-" gorm:"default:false; type:bool"`
	InvitedBy              string     `json:"-"`
	ExcludeUnknownProjects bool       `json:"-"`

	// Public profile. This model is getting out of hand but I can't think of a better way to migrate to a profile model so here goes
	ShowEmailInPublic    bool   `json:"show_email_in_public" gorm:"default:false; type:bool"`
	Hireable             bool   `json:"hireable" gorm:"default:false; type:bool"`
	Name                 string `json:"name" gorm:"default:NULL"`
	Username             string `json:"username" gorm:"unique; default:NULL"`
	Bio                  string `json:"bio" gorm:"default:NULL"`
	GithubHandle         string `json:"github_handle" gorm:"default:NULL"`
	TwitterHandle        string `json:"twitter_handle" gorm:"default:NULL"`
	LinkedInHandle       string `json:"linked_in_handle" gorm:"default:NULL"`
	HeartbeatsTimeoutSec int    `json:"heartbeats_timeout_sec" gorm:"default:231"` // https://github.com/muety/wakapi/issues/156
	PublicLeaderboard    bool   `json:"public_leaderboard" gorm:"default:true; type:bool"`
}

type UserDataUpdate struct {
	Email             string `schema:"email"`
	Location          string `schema:"location"`
	ReportsWeekly     bool   `schema:"reports_weekly"`
	PublicLeaderboard bool   `schema:"public_leaderboard"`
}

type TimeByUser struct {
	User string
	Time CustomTime
}

type CountByUser struct {
	User  string
	Count int64
}

func (u *User) Identity() string {
	return u.ID
}

func (u *User) TZ() *time.Location {
	if u.Location == "" {
		return time.Local
	}
	tz, err := time.LoadLocation(u.Location)
	if err != nil {
		return time.Local
	}
	return tz
}

// TZOffset returns the time difference between the user's current time zone and UTC
// TODO: is this actually working??
func (u *User) TZOffset() time.Duration {
	_, offset := time.Now().In(u.TZ()).Zone()
	return time.Duration(offset * int(time.Second))
}

func (u *User) AvatarURL(urlTemplate string) string {
	urlTemplate = strings.ReplaceAll(urlTemplate, "{username}", u.ID)
	urlTemplate = strings.ReplaceAll(urlTemplate, "{email}", u.Email)
	if strings.Contains(urlTemplate, "{username_hash}") {
		urlTemplate = strings.ReplaceAll(urlTemplate, "{username_hash}", fmt.Sprintf("%x", md5.Sum([]byte(u.ID))))
	}
	if strings.Contains(urlTemplate, "{email_hash}") {
		urlTemplate = strings.ReplaceAll(urlTemplate, "{email_hash}", fmt.Sprintf("%x", md5.Sum([]byte(u.Email))))
	}
	return urlTemplate
}

func (u *User) HeartbeatsTimeout() time.Duration {
	if u.HeartbeatsTimeoutSec > 0 {
		return time.Duration(u.HeartbeatsTimeoutSec) * time.Second
	}
	return DefaultHeartbeatsTimeout
}

// WakaTimeURL returns the user's effective WakaTime URL, i.e. a custom one (which could also point to another Wakapi instance) or fallback if not specified otherwise.
func (u *User) WakaTimeURL(fallback string) string {
	if u.WakatimeApiUrl != "" {
		return strings.TrimSuffix(u.WakatimeApiUrl, "/")
	}
	return fallback
}

func (u *User) AnyDataShared() bool {
	return u.ShareDataMaxDays != 0 && (u.ShareEditors || u.ShareLanguages || u.ShareProjects || u.ShareOSs || u.ShareMachines || u.ShareLabels)
}

func (r *UserDataUpdate) IsValid() bool {
	return ValidateEmail(r.Email) && ValidateTimezone(r.Location)
}

func ValidateUsername(username string) bool {
	return len(username) >= 1 && username != "current" && !strings.Contains(username, " ")
}

// ValidateEmail checks that, if an email address is given, it has proper syntax and (if not in dev mode) an MX record exists for the domain
func ValidateEmail(email string) bool {
	return email == "" || (mailRegex.MatchString(email) && (conf.Get().IsDev() || utils.CheckEmailMX(email)))
}

func ValidateIsValidEmail(email string) bool {
	return mailRegex.MatchString(email)
}

// IsReportingTimezone accepts explicit IANA time zones, including UTC.
func IsReportingTimezone(tz string) bool {
	return tz != "" && tz != "Local" && len(tz) <= 255 && ValidateTimezone(tz)
}

func ValidateTimezone(tz string) bool {
	_, err := time.LoadLocation(tz)
	return err == nil
}
