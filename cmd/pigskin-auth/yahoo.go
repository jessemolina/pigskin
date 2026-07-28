package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	nethttp "net/http"
	"net/url"
	"os/exec"
	"runtime"
	"time"

	"github.com/mentaurolabs/go-auth/oauth2"
	"github.com/jessemolina/pigskin/pkg/yahoo"
	xoauth2 "golang.org/x/oauth2"
)

// callbackTimeout caps how long we wait for the user to complete the OAuth
// consent flow in their browser.
const callbackTimeout = 5 * time.Minute

// runYahoo runs the Yahoo OAuth 2.0 authorization-code flow with PKCE:
//   1. Build an oauth2.Client with FileStore persistence
//   2. Generate a CSRF-preventing state
//   3. Print the authorization URL (and try to open it in the user's browser)
//   4. Spin an HTTPS callback server (self-signed cert) on the redirect URI
//   5. On callback: validate state, exchange code for token
//   6. Token is persisted to FileStore automatically by Exchange
func runYahoo(ctx context.Context, log *slog.Logger, cfg *CLIConfig) error {
	xcfg := &xoauth2.Config{
		ClientID:     cfg.Yahoo.ClientID,
		ClientSecret: cfg.Yahoo.ClientSecret,
		RedirectURL:  cfg.Yahoo.RedirectURI,
		Endpoint:     yahoo.Endpoint(),
		Scopes:       yahoo.Scopes,
	}

	store := oauth2.NewFileStore(cfg.Yahoo.TokenPath)
	oc := oauth2.NewClient(xcfg, yahoo.TokenStoreKey,
		oauth2.WithTokenStore(store),
		oauth2.WithPKCE(),
		oauth2.WithLogger(log),
	)

	state, err := randomState()
	if err != nil {
		return fmt.Errorf("generate state: %w", err)
	}

	authURL := oc.AuthCodeURL(state)
	fmt.Println()
	fmt.Println("Open this URL in your browser to authorize pigskin:")
	fmt.Println()
	fmt.Println("  " + authURL)
	fmt.Println()

	if err := openBrowser(authURL); err != nil {
		log.Debug("could not open browser automatically", "err", err)
	}

	redirURL, err := url.Parse(cfg.Yahoo.RedirectURI)
	if err != nil {
		return fmt.Errorf("parse redirect uri: %w", err)
	}

	code, err := waitForCallback(ctx, log, redirURL, state)
	if err != nil {
		return err
	}

	token, err := oc.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("exchange code for token: %w", err)
	}

	fmt.Printf("\npigskin-auth: token saved to %s\n", cfg.Yahoo.TokenPath)
	if !token.Expiry.IsZero() {
		fmt.Printf("access token expires at %s (refresh token persisted)\n", token.Expiry.Format(time.RFC3339))
	}
	return nil
}

// waitForCallback binds an HTTPS server to the redirect URI's host:port,
// waits for a Yahoo callback that matches the CSRF state, and returns the
// authorization code.
func waitForCallback(ctx context.Context, log *slog.Logger, redirURL *url.URL, state string) (string, error) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := nethttp.NewServeMux()
	mux.HandleFunc(redirURL.Path, func(w nethttp.ResponseWriter, r *nethttp.Request) {
		gotState := r.URL.Query().Get("state")
		if gotState != state {
			nethttp.Error(w, "state mismatch — possible CSRF attempt", nethttp.StatusBadRequest)
			errCh <- fmt.Errorf("callback state mismatch (got %q)", gotState)
			return
		}
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			desc := r.URL.Query().Get("error_description")
			nethttp.Error(w, "authorization failed: "+errMsg, nethttp.StatusBadRequest)
			errCh <- fmt.Errorf("yahoo denied authorization: %s (%s)", errMsg, desc)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			nethttp.Error(w, "callback missing code parameter", nethttp.StatusBadRequest)
			errCh <- fmt.Errorf("callback missing code parameter")
			return
		}
		fmt.Fprintln(w, "pigskin-auth: authorization received. You may close this window.")
		codeCh <- code
	})

	host := redirURL.Hostname()
	if host == "" {
		host = "localhost"
	}
	cert, err := selfSignedCert(host)
	if err != nil {
		return "", fmt.Errorf("generate self-signed cert: %w", err)
	}

	port := redirURL.Port()
	if port == "" {
		port = "443"
	}
	srv := &nethttp.Server{
		Addr:      net.JoinHostPort("", port),
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}

	go func() {
		if err := srv.ListenAndServeTLS("", ""); err != nil && err != nethttp.ErrServerClosed {
			errCh <- fmt.Errorf("callback server: %w", err)
		}
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Info("waiting for OAuth callback", "listen", srv.Addr, "path", redirURL.Path, "timeout", callbackTimeout)

	select {
	case code := <-codeCh:
		return code, nil
	case err := <-errCh:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(callbackTimeout):
		return "", fmt.Errorf("timeout waiting for OAuth callback after %s", callbackTimeout)
	}
}

// randomState returns 32 bytes of cryptographic randomness, base64-url
// encoded, for use as OAuth 2.0 CSRF state.
func randomState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// selfSignedCert generates a short-lived TLS certificate valid for the
// given host (typically "localhost"). Browsers will warn on first visit;
// user must click through. The certificate lives in memory only — no disk
// side effect.
func selfSignedCert(host string) (tls.Certificate, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}

	template := x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{Organization: []string{"pigskin-auth"}},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{host},
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey:  priv,
	}, nil
}

// openBrowser attempts to open url in the user's default browser.
// Best-effort — failure is not fatal; the URL is printed to stdout so the
// user can copy/paste.
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	return cmd.Start()
}
