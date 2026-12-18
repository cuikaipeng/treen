package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const defaultAuthBaseURL = "https://github.com"

// DeviceCode holds the response from starting a GitHub OAuth Device Flow.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// DevicePollStatus reports the outcome of one device token polling attempt.
type DevicePollStatus string

const (
	PollOK      DevicePollStatus = "ok"
	PollPending DevicePollStatus = "authorization_pending"
	PollSlow    DevicePollStatus = "slow_down"
	PollExpired DevicePollStatus = "expired_token"
	PollDenied  DevicePollStatus = "access_denied"
)

func (c *Client) authBase() string {
	if c != nil && c.AuthBaseURL != "" {
		return strings.TrimRight(c.AuthBaseURL, "/")
	}
	return defaultAuthBaseURL
}

// RequestDeviceCode initiates RFC 8628 / GitHub OAuth Device Flow for clientID.
func (c *Client) RequestDeviceCode(ctx context.Context, clientID, scope string) (*DeviceCode, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil, fmt.Errorf("GitHub OAuth Client ID is required")
	}
	if strings.TrimSpace(scope) == "" {
		scope = "repo read:user"
	}
	form := url.Values{
		"client_id": {clientID},
		"scope":     {scope},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authBase()+"/login/device/code", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Treen-Git-Client")

	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("GitHub device auth returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		DeviceCode
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out.Error != "" {
		msg := out.Error
		if out.ErrorDescription != "" {
			msg = out.ErrorDescription
		}
		return nil, fmt.Errorf("GitHub: %s", msg)
	}
	if out.Interval <= 0 {
		out.Interval = 5
	}
	if out.VerificationURI == "" {
		out.VerificationURI = "https://github.com/login/device"
	}
	return &out.DeviceCode, nil
}

// PollDeviceToken checks whether the user has authorized deviceCode.
func (c *Client) PollDeviceToken(ctx context.Context, clientID, deviceCode string) (token string, status DevicePollStatus, err error) {
	form := url.Values{
		"client_id":   {strings.TrimSpace(clientID)},
		"device_code": {strings.TrimSpace(deviceCode)},
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authBase()+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Treen-Git-Client")

	resp, err := c.http().Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", "", err
	}
	var out struct {
		AccessToken      string `json:"access_token"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", err
	}
	if out.AccessToken != "" {
		return out.AccessToken, PollOK, nil
	}
	switch DevicePollStatus(out.Error) {
	case PollPending:
		return "", PollPending, nil
	case PollSlow:
		return "", PollSlow, nil
	case PollExpired:
		return "", PollExpired, fmt.Errorf("authorization code expired")
	case PollDenied:
		return "", PollDenied, fmt.Errorf("authorization was canceled")
	default:
		msg := out.Error
		if out.ErrorDescription != "" {
			msg = out.ErrorDescription
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return "", "", fmt.Errorf("GitHub: %s", msg)
	}
}
