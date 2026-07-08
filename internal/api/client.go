package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Aayush9029/seedr/internal/config"
)

const (
	ResourceURL  = "https://www.seedr.cc/oauth_test/resource.php"
	RestURL      = "https://www.seedr.cc/rest"
	TokenURL     = "https://www.seedr.cc/oauth_test/token.php"
	DeviceCodeURL = "https://www.seedr.cc/api/device/code"
	DeviceAuthURL = "https://www.seedr.cc/api/device/authorize"
	ClientID     = "seedr_chrome"
)

// Client handles all API communication with seedr.cc.
type Client struct {
	cfg    *config.Config
	http   *http.Client
}

// NewClient creates a new API client from config.
func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Login authenticates with email and password, saving tokens to config.
func (c *Client) Login(email, password string) error {
	form := url.Values{
		"grant_type": {"password"},
		"client_id":  {ClientID},
		"type":       {"login"},
		"username":   {email},
		"password":   {password},
	}

	resp, err := c.http.PostForm(TokenURL, form)
	if err != nil {
		return fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()

	var auth AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		return fmt.Errorf("decoding login response: %w", err)
	}

	if auth.Error != "" {
		return fmt.Errorf("login failed: %s — %s", auth.Error, auth.ErrorDesc)
	}

	c.cfg.Email = email
	c.cfg.AccessToken = auth.AccessToken
	c.cfg.RefreshToken = auth.RefreshToken
	return c.cfg.Save()
}

// RefreshToken refreshes the access token using the stored refresh token.
func (c *Client) RefreshToken() error {
	if c.cfg.RefreshToken == "" {
		return fmt.Errorf("no refresh token available, please login again")
	}

	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {c.cfg.RefreshToken},
		"client_id":     {ClientID},
	}

	resp, err := c.http.PostForm(TokenURL, form)
	if err != nil {
		return fmt.Errorf("refresh request: %w", err)
	}
	defer resp.Body.Close()

	var auth AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		return fmt.Errorf("decoding refresh response: %w", err)
	}

	if auth.Error != "" {
		return fmt.Errorf("token refresh failed: %s — %s", auth.Error, auth.ErrorDesc)
	}

	c.cfg.AccessToken = auth.AccessToken
	if auth.RefreshToken != "" {
		c.cfg.RefreshToken = auth.RefreshToken
	}
	return c.cfg.Save()
}

// apiPost sends a POST request to the resource URL with the given form data.
// Automatically handles token refresh on expired_token errors.
func (c *Client) apiPost(form url.Values, result interface{}) error {
	return c.apiPostRetry(form, result, true)
}

func (c *Client) apiPostRetry(form url.Values, result interface{}, retry bool) error {
	u := ResourceURL + "?access_token=" + url.QueryEscape(c.cfg.AccessToken)

	resp, err := c.http.PostForm(u, form)
	if err != nil {
		return fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	// Check for expired token
	if retry {
		var generic GenericResponse
		if json.Unmarshal(body, &generic) == nil && generic.Error == "expired_token" {
			if err := c.RefreshToken(); err != nil {
				return fmt.Errorf("token expired and refresh failed: %w", err)
			}
			return c.apiPostRetry(form, result, false)
		}
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decoding response: %w (body: %s)", err, string(body))
	}
	return nil
}

// apiGet sends a GET request to the resource URL.
func (c *Client) apiGet(params url.Values, result interface{}) error {
	return c.apiGetRetry(params, result, true)
}

func (c *Client) apiGetRetry(params url.Values, result interface{}, retry bool) error {
	params.Set("access_token", c.cfg.AccessToken)
	u := ResourceURL + "?" + params.Encode()

	resp, err := c.http.Get(u)
	if err != nil {
		return fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	// Check for expired token
	if retry {
		var generic GenericResponse
		if json.Unmarshal(body, &generic) == nil && generic.Error == "expired_token" {
			if err := c.RefreshToken(); err != nil {
				return fmt.Errorf("token expired and refresh failed: %w", err)
			}
			return c.apiGetRetry(params, result, false)
		}
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decoding response: %w (body: %s)", err, string(body))
	}
	return nil
}

// restPost sends a Bearer-authenticated POST to the REST API, refreshing the
// token once on a 401.
func (c *Client) restPost(path string, form url.Values, result interface{}) error {
	return c.restPostRetry(path, form, result, true)
}

func (c *Client) restPostRetry(path string, form url.Values, result interface{}, retry bool) error {
	req, err := http.NewRequest("POST", RestURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+c.cfg.AccessToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized && retry {
		if err := c.RefreshToken(); err != nil {
			return fmt.Errorf("token expired and refresh failed: %w", err)
		}
		return c.restPostRetry(path, form, result, false)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("api error %d: %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decoding response: %w (body: %s)", err, string(body))
	}
	return nil
}

// restJSON sends a JSON-bodied request to the REST API, refreshing the token
// once on a 401. Some routes (folder download/archive) read parameters from a
// JSON body even on GET.
func (c *Client) restJSON(method, path string, payload interface{}, result interface{}) error {
	return c.restJSONRetry(method, path, payload, result, true)
}

func (c *Client) restJSONRetry(method, path string, payload interface{}, result interface{}, retry bool) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding request: %w", err)
	}
	req, err := http.NewRequest(method, RestURL+path, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.AccessToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized && retry {
		if err := c.RefreshToken(); err != nil {
			return fmt.Errorf("token expired and refresh failed: %w", err)
		}
		return c.restJSONRetry(method, path, payload, result, false)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("api error %d: %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decoding response: %w (body: %s)", err, string(body))
	}
	return nil
}

// httpGet fetches a URL and decodes JSON into result.
func (c *Client) httpGet(rawURL string, result interface{}) error {
	resp, err := c.http.Get(rawURL)
	if err != nil {
		return fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}

// stripCallback removes a JSONP callback wrapper from a progress URL.
func stripCallback(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Del("callback")
	u.RawQuery = q.Encode()
	return u.String()
}

// FormatSize returns a human-readable size string.
func FormatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.1f TB", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// IsTokenError checks if an error string indicates an auth problem.
func IsTokenError(errStr string) bool {
	return strings.Contains(errStr, "expired_token") || strings.Contains(errStr, "invalid_token")
}

// ProgressWriter wraps an io.Writer and reports progress.
type ProgressWriter struct {
	Writer   io.Writer
	Total    int64
	Written  int64
	OnUpdate func(written, total int64)
}

func (pw *ProgressWriter) Write(p []byte) (int, error) {
	n, err := pw.Writer.Write(p)
	pw.Written += int64(n)
	if pw.OnUpdate != nil {
		pw.OnUpdate(pw.Written, pw.Total)
	}
	return n, err
}

// DownloadFile downloads a URL to a local file with progress reporting.
func (c *Client) DownloadFile(downloadURL, destPath string, onProgress func(written, total int64)) error {
	dlClient := &http.Client{
		Timeout: 0, // no timeout for large downloads
	}

	resp, err := dlClient.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("download request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %s", resp.Status)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer out.Close()

	pw := &ProgressWriter{
		Writer:   out,
		Total:    resp.ContentLength,
		OnUpdate: onProgress,
	}

	if _, err := io.Copy(pw, resp.Body); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}
