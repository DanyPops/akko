package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gcal "google.golang.org/api/calendar/v3"
)

const (
	credentialsFile = "gcal-credentials.json"
	tokenFile       = "gcal-token.json"
	callbackPort    = "8085"
	callbackPath    = "/oauth/callback"
)

// configDir returns $XDG_CONFIG_HOME/utiqa (defaults to ~/.config/utiqa).
func configDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "utiqa")
}

// credentialsPath returns the path to credentials.json downloaded from
// Google Cloud Console (OAuth 2.0 Client ID → Desktop App).
func credentialsPath() string {
	return filepath.Join(configDir(), credentialsFile)
}

// tokenPath returns where the refresh token is persisted.
func tokenPath() string {
	return filepath.Join(configDir(), tokenFile)
}

// newOAuthConfig builds the OAuth2 config from credentials.json.
func newOAuthConfig() (*oauth2.Config, error) {
	data, err := os.ReadFile(credentialsPath())
	if err != nil {
		return nil, fmt.Errorf(
			"credentials not found at %s — download from Google Cloud Console → APIs & Services → Credentials → OAuth 2.0 Client ID (Desktop App): %w",
			credentialsPath(), err,
		)
	}
	cfg, err := google.ConfigFromJSON(data, gcal.CalendarReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("parse credentials: %w", err)
	}
	cfg.RedirectURL = "http://localhost:" + callbackPort + callbackPath
	return cfg, nil
}

// loadToken reads a persisted OAuth2 token. Returns nil if not present.
func loadToken() *oauth2.Token {
	data, err := os.ReadFile(tokenPath())
	if err != nil {
		return nil
	}
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil
	}
	return &tok
}

// saveToken persists the OAuth2 token to disk.
func saveToken(tok *oauth2.Token) error {
	if err := os.MkdirAll(configDir(), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tokenPath(), data, 0o600)
}

// newHTTPClient returns an authenticated HTTP client.
// On first run, performs the browser OAuth2 flow and saves the token.
func newHTTPClient(ctx context.Context) (*http.Client, error) {
	cfg, err := newOAuthConfig()
	if err != nil {
		return nil, err
	}

	tok := loadToken()
	if tok != nil && tok.Valid() {
		return cfg.Client(ctx, tok), nil
	}

	// Need to (re-)authenticate.
	newTok, err := runOAuthFlow(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := saveToken(newTok); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not save token: %v\n", err)
	}
	return cfg.Client(ctx, newTok), nil
}

// runOAuthFlow runs the browser-based OAuth2 flow with a local callback server.
func runOAuthFlow(ctx context.Context, cfg *oauth2.Config) (*oauth2.Token, error) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{Addr: ":" + callbackPort}
	http.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no code in callback")
			fmt.Fprintln(w, "Authentication failed — no code received.")
			return
		}
		codeCh <- code
		fmt.Fprintln(w, "✓ Authentication successful — you can close this tab.")
	})

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	authURL := cfg.AuthCodeURL("state", oauth2.AccessTypeOffline)
	fmt.Fprintf(os.Stderr, "\nutiqa calendar: first-time Google Calendar authorisation\n")
	fmt.Fprintf(os.Stderr, "Opening browser → %s\n\n", authURL)

	// Try to open the browser automatically.
	exec.Command("xdg-open", authURL).Start() //nolint:errcheck

	// Wait for code or error.
	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		return nil, err
	case <-time.After(5 * time.Minute):
		return nil, fmt.Errorf("OAuth2 flow timed out after 5 minutes")
	}

	ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx2) //nolint:errcheck

	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("token exchange: %w", err)
	}
	return tok, nil
}
