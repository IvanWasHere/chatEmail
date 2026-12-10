// Package oauth runs the OAuth2 authorization-code + PKCE flow for Gmail and Microsoft
// through the system browser and a loopback redirect, as recommended for native apps (RFC 8252).
package oauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// ClientConfig is the app registration supplied by whoever builds chatMail
// (Settings → Accounts, or the CHATMAIL_*_CLIENT_ID environment variables).
type ClientConfig struct {
	ClientID     string
	ClientSecret string // Google "installed app" secrets are not confidential; Microsoft public clients have none.
}

func Config(provider string, cc ClientConfig, redirect string) (*oauth2.Config, error) {
	if cc.ClientID == "" {
		return nil, fmt.Errorf("no OAuth client ID configured for %s; add one in Settings → Accounts or use an app password", provider)
	}
	switch provider {
	case "gmail":
		return &oauth2.Config{
			ClientID: cc.ClientID, ClientSecret: cc.ClientSecret, RedirectURL: redirect,
			Scopes: []string{"https://mail.google.com/"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
		}, nil
	case "microsoft":
		return &oauth2.Config{
			ClientID: cc.ClientID, RedirectURL: redirect,
			Scopes: []string{
				"https://outlook.office.com/IMAP.AccessAsUser.All",
				"https://outlook.office.com/SMTP.Send",
				"offline_access",
			},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
				TokenURL: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
			},
		}, nil
	}
	return nil, fmt.Errorf("provider %q does not use OAuth", provider)
}

// Authorize opens the browser (via openURL), waits for the redirect and returns the token.
func Authorize(ctx context.Context, provider string, cc ClientConfig, loginHint string, openURL func(string)) (*oauth2.Token, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/callback", ln.Addr().(*net.TCPAddr).Port)
	cfg, err := Config(provider, cc, redirect)
	if err != nil {
		return nil, err
	}
	stateB := make([]byte, 16)
	_, _ = rand.Read(stateB)
	state := hex.EncodeToString(stateB)
	verifier := oauth2.GenerateVerifier()

	opts := []oauth2.AuthCodeOption{oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier)}
	if provider == "gmail" {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", "consent"))
	}
	if loginHint != "" {
		opts = append(opts, oauth2.SetAuthURLParam("login_hint", loginHint))
	}
	authURL := cfg.AuthCodeURL(state, opts...)

	type result struct {
		code string
		err  error
	}
	resCh := make(chan result, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if e := q.Get("error"); e != "" {
			fmt.Fprint(w, page("Sign-in was cancelled", "You can close this tab and return to chatMail."))
			resCh <- result{err: fmt.Errorf("authorization failed: %s", e)}
			return
		}
		if q.Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			resCh <- result{err: errors.New("state mismatch")}
			return
		}
		fmt.Fprint(w, page("You're signed in 🌿", "You can close this tab and return to chatMail."))
		resCh <- result{code: q.Get("code")}
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	openURL(authURL)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	select {
	case <-ctx.Done():
		return nil, errors.New("timed out waiting for browser sign-in")
	case r := <-resCh:
		if r.err != nil {
			return nil, r.err
		}
		return cfg.Exchange(ctx, r.code, oauth2.VerifierOption(verifier))
	}
}

// AccessToken turns a stored refresh token into a fresh access token.
func AccessToken(ctx context.Context, provider string, cc ClientConfig, refreshToken string) (string, error) {
	cfg, err := Config(provider, cc, "")
	if err != nil {
		return "", err
	}
	tok, err := cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken}).Token()
	if err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}
	return tok.AccessToken, nil
}

func page(title, body string) string {
	return `<!doctype html><meta charset="utf-8"><title>chatMail</title><body style="font-family:-apple-system,Segoe UI,Inter,sans-serif;background:#F7FBF8;color:#2E3A33;display:grid;place-items:center;height:100vh;margin:0"><div style="background:#fff;border:1px solid #E0EBE3;border-radius:16px;padding:32px 40px;text-align:center"><h2 style="margin:0 0 8px">` +
		title + `</h2><p style="color:#6B7A72;margin:0">` + body + `</p></div></body>`
}
