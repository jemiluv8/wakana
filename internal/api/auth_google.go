package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/integrations/google"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/utils"
	"gorm.io/gorm"
)

var (
	googleCodeVerifier = regexp.MustCompile("^[A-Za-z0-9._~-]{43,128}$")
	errGoogleEmail     = errors.New("Sign in with your email code to use this address")
	errGoogleSignup    = errors.New("Registration is disabled on this server")
)

func (a *APIv1) GoogleOauth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, message string) {
		helpers.RespondJSON(w, r, status, map[string]any{"message": message, "status": status})
	}

	security := a.config.Security
	frontendURI := strings.TrimRight(security.FrontendUri, "/")
	if frontendURI == "" {
		frontendURI = a.config.Server.GetFrontendUri()
	}
	if security.GoogleClientID == "" || security.GoogleClientSecret == "" || frontendURI == "" {
		fail(http.StatusServiceUnavailable, "Google sign-in is unavailable")
		return
	}

	var params struct {
		OauthCode
		CodeVerifier string `json:"code_verifier"`
	}
	body := http.MaxBytesReader(w, r.Body, 8<<10)
	if err := json.NewDecoder(body).Decode(&params); err != nil ||
		params.Code == "" || !googleCodeVerifier.MatchString(params.CodeVerifier) {
		fail(http.StatusBadRequest, "Invalid Google sign-in request")
		return
	}

	log.Printf(
		"Google OAuth: redirect=%q codeLen=%d verifierLen=%d clientIDSet=%t secretSet=%t",
		frontendURI+"/api/oauth/callback/google",
		len(params.Code),
		len(params.CodeVerifier),
		security.GoogleClientID != "",
		security.GoogleClientSecret != "",
	)

	profile, err := google.GetUser(
		r.Context(),
		security.GoogleClientID,
		security.GoogleClientSecret,
		frontendURI+"/api/oauth/callback/google",
		params.Code,
		params.CodeVerifier,
	)

	if err != nil {
		log.Printf("Google OAuth failed: %v", err)
		fail(http.StatusUnauthorized, "Google could not verify this sign-in")
		return
	}

	var user models.User
	isNewUser := false
	err = a.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		// Serialize first sign-ins across server instances, including retries for the same subject.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(1, hashtext(?))", profile.Subject).Error; err != nil {
			return err
		}

		var link models.UserOauth
		err := tx.Where(&models.UserOauth{Provider: "google", ProviderID: profile.Subject}).First(&link).Error
		if err == nil {
			return tx.First(&user, "id = ?", link.UserID).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if !profile.HasGoogleHostedEmail() {
			return errGoogleEmail
		}
		// Two Google identities can present the same address after a Workspace reassignment.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(2, hashtext(?))", profile.Email).Error; err != nil {
			return err
		}
		err = tx.Where("email = ?", profile.Email).First(&user).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if !a.config.IsDev() && !security.AllowSignup {
				return errGoogleSignup
			}
			password, err := utils.GenerateRandomPassword(24)
			if err != nil {
				return err
			}
			created, err := createOAuthUser(tx, profile.Email, password, security.PasswordSalt)
			if err != nil {
				return err
			}
			user = *created
			isNewUser = true
		case err != nil:
			return err
		default:
			if !user.EmailVerified {
				return errGoogleEmail
			}
			err := tx.Where(&models.UserOauth{Provider: "google", UserID: user.ID}).First(&link).Error
			if err == nil {
				return errGoogleEmail
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}

		return tx.Create(&models.UserOauth{
			ID:         uuid.NewString(),
			UserID:     user.ID,
			Provider:   "google",
			ProviderID: profile.Subject,
			Email:      &profile.Email,
			Handle:     profile.Name,
			AvatarUrl:  profile.Picture,
		}).Error
	})
	if err != nil {
		if errors.Is(err, errGoogleEmail) || errors.Is(err, errGoogleSignup) {
			fail(http.StatusForbidden, err.Error())
		} else {
			fail(http.StatusInternalServerError, "Could not sign in with Google")
		}
		return
	}

	user.LastLoggedInAt = models.CustomTime(time.Now())
	if err := a.db.WithContext(r.Context()).Model(&user).Update("last_logged_in_at", user.LastLoggedInAt).Error; err != nil {
		fail(http.StatusInternalServerError, "Could not sign in with Google")
		return
	}

	response, err := helpers.MakeAuthSuccessResponse(&helpers.AuthSuccessResponse{
		Message:   "Login Successful",
		User:      &user,
		OauthUser: &models.UserOauth{AvatarUrl: profile.Picture},
		IsNewUser: isNewUser,
	})
	if err != nil {
		fail(http.StatusInternalServerError, "Could not sign in with Google")
		return
	}
	helpers.RespondJSON(w, r, http.StatusCreated, response)
}
