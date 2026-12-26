package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type User struct {
	Subject       string  `json:"sub"`
	Email         string  `json:"email"`
	EmailVerified bool    `json:"email_verified"`
	HostedDomain  string  `json:"hd"`
	Name          *string `json:"name"`
	Picture       *string `json:"picture"`
}

func (u User) HasGoogleHostedEmail() bool {
	return u.EmailVerified && (strings.HasSuffix(u.Email, "@gmail.com") || u.HostedDomain != "")
}

var client = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
}

// GetUser exchanges a code with Google, then reads the identity using the resulting access token.
func GetUser(ctx context.Context, clientID, clientSecret, redirectURI, code, verifier string) (*User, error) {
	form := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"code_verifier": {verifier},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := readJSON(request, &token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, errors.New("Google returned no access token")
	}

	request, err = http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)

	var user User
	if err := readJSON(request, &user); err != nil {
		return nil, err
	}

	user.Email = strings.ToLower(user.Email)
	if user.Subject == "" || len(user.Subject) > 255 || user.Email == "" || !user.EmailVerified {
		return nil, errors.New("Google returned no subject or verified email")
	}
	return &user, nil
}

func readJSON(request *http.Request, payload any) error {
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Google OAuth endpoint %s returned HTTP %d", request.URL.Path, response.StatusCode)
	}
	return json.NewDecoder(response.Body).Decode(payload)
}
