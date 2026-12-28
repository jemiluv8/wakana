//go:build e2e

package e2e

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/muety/wakapi/models"
	v1 "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/stretchr/testify/require"
)

const (
	authURL   = "http://wakana/api/v1/auth"
	createOTP = "/otp/create"
	verifyOTP = "/otp/verify"
	verifier  = "e2e-verifier-for-wakana-otp-login-1234567890"
)

var otpPattern = regexp.MustCompile(`>\s*([0-9]{6})\s*</span>`)

type authUser struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	IsNewUser     *bool  `json:"is_new_user"`
	EmailVerified bool   `json:"email_verified"`
}

type authResult struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Data    struct {
		Token string   `json:"token"`
		User  authUser `json:"user"`
	} `json:"data"`
}

func TestOTPLogin(t *testing.T) {
	smtpAddr, inbox := startSMTPCapture(t)
	client, db, _ := startAPI(t, smtpAddr)

	t.Run("create validation", func(t *testing.T) {
		for _, tc := range []struct {
			name, body, message string
		}{
			{"malformed JSON", `{`, "Invalid request"},
			{"missing email", `{"code_challenge":"challenge","challenge_method":"S256"}`, "Email is Required"},
			{"invalid email", `{"email":"invalid","code_challenge":"challenge","challenge_method":"S256"}`, "Invalid email"},
			{"missing challenge", `{"email":"validation@example.test","challenge_method":"S256"}`, "code_challenge is Required"},
			{"missing method", `{"email":"validation@example.test","code_challenge":"challenge"}`, "challenge_method is Required"},
			{"unsupported method", `{"email":"validation@example.test","code_challenge":"challenge","challenge_method":"S512"}`, "challenge_method must be either S256 or plain"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				requireAuthError(t, client, createOTP, tc.body, tc.message)
				require.Empty(t, inbox)
			})
		}
	})

	t.Run("verify validation", func(t *testing.T) {
		for _, tc := range []struct {
			name, body string
		}{
			{"missing email", `{"otp":"123456","code_verifier":"verifier"}`},
			{"missing OTP", `{"email":"validation@example.test","code_verifier":"verifier"}`},
			{"missing verifier", `{"email":"validation@example.test","otp":"123456"}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				requireAuthError(t, client, verifyOTP, tc.body, "Email, OTP, and code_verifier are required")
			})
		}
		requireAuthError(t, client, verifyOTP, `{"email":"invalid","otp":"123456","code_verifier":"verifier"}`, "Invalid email")
		response, body := postAuth(t, client, verifyOTP, `{`, http.StatusBadRequest)
		require.Equal(t, "Invalid request body\n", string(body))
		require.Empty(t, response.Cookies())
	})

	t.Run("new user with S256 and token", func(t *testing.T) {
		const email = "new-otp@example.test"
		req := authRequest(t, http.MethodGet, "/me", "")
		doAuth(t, client, req, http.StatusUnauthorized)

		digest := sha256.Sum256([]byte(verifier))
		challenge := base64.RawURLEncoding.EncodeToString(digest[:])
		code := requestOTP(t, client, inbox, models.InitiateOTPRequest{
			Email: " New User <NEW-OTP@EXAMPLE.TEST> ", CodeChallenge: challenge, ChallengeMethod: "S256",
		}, email)

		login := models.ValidateOTPRequest{Email: " NEW-OTP@example.test ", OTP: code, CodeVerifier: verifier}
		loginWithTimezone := struct {
			models.ValidateOTPRequest
			Timezone string `json:"timezone"`
		}{ValidateOTPRequest: login, Timezone: "Asia/Tokyo"}
		response, body := postAuth(t, client, verifyOTP, authJSON(t, loginWithTimezone), http.StatusCreated)
		result := readOTPLogin(t, body, email, true)
		require.Empty(t, response.Cookies())
		var location string
		require.NoError(t, db.QueryRow(context.Background(), "SELECT location FROM users WHERE id = $1", result.Data.User.ID).Scan(&location))
		require.Empty(t, location, "OTP verification does not set a reporting time zone")

		const defaultTimezone = "/api/v1/profile/reporting-timezone/default"
		req = newHeartbeatRequest(t, http.MethodPut, defaultTimezone, "", `{"timezone":"Asia/Tokyo"}`)
		doAuth(t, client, req, http.StatusUnauthorized)
		req = newHeartbeatRequest(t, http.MethodPut, defaultTimezone, "", `{"timezone":"Asia/Tokyo"}`)
		req.Header.Set("token", result.Data.Token)
		doAuth(t, client, req, http.StatusNoContent)
		require.NoError(t, db.QueryRow(context.Background(), "SELECT location FROM users WHERE id = $1", result.Data.User.ID).Scan(&location))
		require.Equal(t, "Asia/Tokyo", location)

		const profile = "/api/v1/profile"
		for _, change := range []struct {
			location string
			status   int
		}{
			{"Invalid/Zone", http.StatusBadRequest},
			{"America/Los_Angeles", http.StatusOK},
		} {
			req = newHeartbeatRequest(t, http.MethodPut, profile, "", authJSON(t, map[string]string{"location": change.location}))
			req.Header.Set("token", result.Data.Token)
			doAuth(t, client, req, change.status)
		}
		require.NoError(t, db.QueryRow(context.Background(), "SELECT location FROM users WHERE id = $1", result.Data.User.ID).Scan(&location))
		require.Equal(t, "America/Los_Angeles", location)

		req = newHeartbeatRequest(t, http.MethodPut, defaultTimezone, "", `{"timezone":"Asia/Tokyo"}`)
		req.Header.Set("token", result.Data.Token)
		doAuth(t, client, req, http.StatusNoContent)
		require.NoError(t, db.QueryRow(context.Background(), "SELECT location FROM users WHERE id = $1", result.Data.User.ID).Scan(&location))
		require.Equal(t, "America/Los_Angeles", location, "the browser default preserves a saved time zone")

		req = authRequest(t, http.MethodGet, "/me", "")
		req.Header.Set("token", result.Data.Token)
		requireAuthenticatedUser(t, client, req, result.Data.User, true)

		req = authRequest(t, http.MethodGet, "/api-key", "")
		req.Header.Set("token", result.Data.Token)
		_, body = doAuth(t, client, req, http.StatusAccepted)
		var credentials struct {
			APIKey string `json:"apiKey"`
		}
		require.NoError(t, json.Unmarshal(body, &credentials))
		require.NotEmpty(t, credentials.APIKey)

		_, body = heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/summaries?dashboard=true",
			credentials.APIKey, "", http.StatusOK)
		var report v1.SummariesViewModel
		require.NoError(t, json.Unmarshal(body, &report))
		reportingLocation, err := time.LoadLocation(location)
		require.NoError(t, err)
		require.Equal(t, time.Now().In(reportingLocation).Format(time.DateOnly), report.ReportingToday)
		require.Len(t, report.Data, 7)
		require.Equal(t, report.ReportingToday, report.Data[6].Range.Date)
		_, offset := report.Data[6].Range.Start.Zone()
		_, expectedOffset := report.Data[6].Range.Start.In(reportingLocation).Zone()
		require.Equal(t, expectedOffset, offset)

		requireAuthError(t, client, verifyOTP, authJSON(t, login), "User not found")
	})

	t.Run("existing user with plain challenge and cookie", func(t *testing.T) {
		const email = "returning-otp@example.test"
		userID, _ := seedUser(t, db, email)
		create := models.InitiateOTPRequest{
			Email: email, CodeChallenge: verifier, ChallengeMethod: "plain", SetCookie: true,
		}
		code := requestOTP(t, client, inbox, create, email)
		create.Email = " RETURNING-OTP@example.test "
		requireAuthError(t, client, createOTP, authJSON(t, create), "an active OTP already exists")
		require.Empty(t, inbox)

		login := models.ValidateOTPRequest{Email: email, OTP: code, CodeVerifier: verifier}
		t.Run("wrong code", func(t *testing.T) {
			wrong := login
			wrong.OTP = "0" + code[1:]
			if wrong.OTP == code {
				wrong.OTP = "1" + code[1:]
			}
			requireAuthError(t, client, verifyOTP, authJSON(t, wrong), "User not found")
		})
		t.Run("wrong verifier", func(t *testing.T) {
			wrong := login
			wrong.CodeVerifier += "-wrong"
			requireAuthError(t, client, verifyOTP, authJSON(t, wrong), "User not found")
		})
		t.Run("different email without a pending code", func(t *testing.T) {
			wrong := login
			wrong.Email = "other-otp@example.test"
			requireAuthError(t, client, verifyOTP, authJSON(t, wrong), "User not found")
		})

		response, body := postAuth(t, client, verifyOTP, authJSON(t, login), http.StatusCreated)
		result := readOTPLogin(t, body, email, false)
		require.Equal(t, userID, result.Data.User.ID)
		cookies := response.Cookies()
		require.Len(t, cookies, 1)
		cookie := cookies[0]
		require.Equal(t, models.AuthCookieKey, cookie.Name)
		require.True(t, cookie.HttpOnly)
		require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
		require.Equal(t, "/", cookie.Path)
		require.Positive(t, cookie.MaxAge)

		req := authRequest(t, http.MethodGet, "/me", "")
		req.AddCookie(cookie)
		requireAuthenticatedUser(t, client, req, result.Data.User, false)

		requireAuthError(t, client, verifyOTP, authJSON(t, login), "User not found")
		requestOTP(t, client, inbox, create, email)
	})

	t.Run("expired code can be replaced", func(t *testing.T) {
		const email = "expired-otp@example.test"
		create := models.InitiateOTPRequest{Email: email, CodeChallenge: verifier, ChallengeMethod: "plain"}
		code := requestOTP(t, client, inbox, create, email)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// Move the stored expiration into the past so the test does not wait three minutes.
		result, err := db.Exec(ctx, `UPDATE otps SET expires_in = $1 WHERE email = $2 AND deleted_at IS NULL`, time.Now().Add(-time.Minute).Unix(), email)
		require.NoError(t, err)
		require.EqualValues(t, 1, result.RowsAffected())

		login := models.ValidateOTPRequest{Email: email, OTP: code, CodeVerifier: verifier}
		requireAuthError(t, client, verifyOTP, authJSON(t, login), "User not found")

		create.CodeChallenge += "-replacement"
		replacement := requestOTP(t, client, inbox, create, email)
		requireAuthError(t, client, verifyOTP, authJSON(t, login), "User not found")
		login.OTP = replacement
		login.CodeVerifier = create.CodeChallenge
		postAuth(t, client, verifyOTP, authJSON(t, login), http.StatusCreated)
	})

	t.Run("repeated code requests are rate limited", func(t *testing.T) {
		const email = "quota+otp@example.test"
		create := models.InitiateOTPRequest{Email: email, CodeChallenge: verifier, ChallengeMethod: "plain"}
		code := requestOTP(t, client, inbox, create, email)
		for range 4 {
			requireAuthError(t, client, createOTP, authJSON(t, create), "an active OTP already exists")
		}
		create.Email = " OTP User <QUOTA+OTP@EXAMPLE.TEST> "
		response, _ := postAuth(t, client, createOTP, authJSON(t, create), http.StatusTooManyRequests)
		require.Equal(t, "60", response.Header.Get("Retry-After"))
		require.Empty(t, inbox)

		login := models.ValidateOTPRequest{Email: create.Email, OTP: code, CodeVerifier: verifier}
		_, body := postAuth(t, client, verifyOTP, authJSON(t, login), http.StatusCreated)
		readOTPLogin(t, body, email, true)
	})

	t.Run("mail delivery rejected", func(t *testing.T) {
		create := models.InitiateOTPRequest{
			Email: rejectedMailRecipient, CodeChallenge: verifier, ChallengeMethod: "plain",
		}
		requireAuthError(t, client, createOTP, authJSON(t, create), "550 Recipient rejected by e2e SMTP server")
		require.Empty(t, inbox)
	})
}

func requestOTP(t *testing.T, client *http.Client, inbox <-chan capturedMail, create models.InitiateOTPRequest, email string) string {
	t.Helper()
	response, body := postAuth(t, client, createOTP, authJSON(t, create), http.StatusAccepted)
	require.Empty(t, response.Cookies())
	require.JSONEq(t, `{"message":"OTP created successfully","success":true}`, string(body))

	// The API completes SMTP delivery before it returns HTTP 202.
	select {
	case message := <-inbox:
		require.Equal(t, email, message.recipient)
		emailMessage, err := mail.ReadMessage(strings.NewReader(message.data))
		require.NoError(t, err)
		require.Equal(t, email, emailMessage.Header.Get("To"))
		require.Equal(t, "Wakana - OTP", emailMessage.Header.Get("Subject"))
		content, err := io.ReadAll(emailMessage.Body)
		require.NoError(t, err)
		codes := otpPattern.FindAllSubmatch(content, -1)
		require.Len(t, codes, 1, "expected exactly one six-digit code in the OTP email")
		return string(codes[0][1])
	default:
		t.Fatal("API accepted the OTP request without delivering a message")
		return ""
	}
}

func readOTPLogin(t *testing.T, body []byte, email string, newUser bool) authResult {
	t.Helper()
	var result authResult
	require.NoError(t, json.Unmarshal(body, &result))
	require.Equal(t, "OTP verified successfully", result.Message)
	require.Equal(t, http.StatusCreated, result.Status)
	require.NotEmpty(t, result.Data.Token)
	require.NotEmpty(t, result.Data.User.ID)
	require.Equal(t, email, result.Data.User.Email)
	require.NotNil(t, result.Data.User.IsNewUser)
	require.Equal(t, newUser, *result.Data.User.IsNewUser)
	return result
}

func requireAuthenticatedUser(t *testing.T, client *http.Client, req *http.Request, expected authUser, verified bool) {
	t.Helper()
	_, body := doAuth(t, client, req, http.StatusAccepted)
	var result struct {
		User authUser `json:"user"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	require.Equal(t, expected.ID, result.User.ID)
	require.Equal(t, expected.Email, result.User.Email)
	require.Equal(t, verified, result.User.EmailVerified)
}

func requireAuthError(t *testing.T, client *http.Client, path, payload, message string) {
	t.Helper()
	response, body := postAuth(t, client, path, payload, http.StatusBadRequest)
	require.Empty(t, response.Cookies())
	require.JSONEq(t, authJSON(t, map[string]any{"status": http.StatusBadRequest, "message": message}), string(body))
}

func authJSON(t *testing.T, payload any) string {
	t.Helper()
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	return string(body)
}

func postAuth(t *testing.T, client *http.Client, path, payload string, status int) (*http.Response, []byte) {
	t.Helper()
	return doAuth(t, client, authRequest(t, http.MethodPost, path, payload), status)
}

func authRequest(t *testing.T, method, path, payload string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, authURL+path, strings.NewReader(payload))
	require.NoError(t, err)
	if payload != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func doAuth(t *testing.T, client *http.Client, req *http.Request, status int) (*http.Response, []byte) {
	t.Helper()
	res, err := client.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, status, res.StatusCode, "%s %s: %s", req.Method, req.URL.Path, body)
	return res, body
}
