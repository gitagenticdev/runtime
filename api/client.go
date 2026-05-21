// Package api provides the HTTP client and server for the runtime.
//
// Client side: Client wraps net/http and signs every request with the
// caller's DID (Ed25519 signature over METHOD+SP+PATH+SP+NONCE).
package api

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gitagenticdev/runtime/auth"
)

// Client signs requests with a DID and talks to a GitAgentic backend.
type Client struct {
	BaseURL string
	DID     *auth.DID
	HTTP    *http.Client
}

// New returns a Client pointing at base (e.g. "https://gitagentic.dev").
func New(base string, did *auth.DID) *Client {
	return &Client{
		BaseURL: strings.TrimRight(base, "/"),
		DID:     did,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// Do performs a signed request and decodes the JSON response into out (may be nil).
func (c *Client) Do(method, path string, body any, out any) error {
	if c.DID == nil {
		return fmt.Errorf("client has no DID; load one first")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	u, err := url.Parse(c.BaseURL + path)
	if err != nil {
		return fmt.Errorf("bad url: %w", err)
	}

	req, err := http.NewRequest(method, u.String(), bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Sign: METHOD + " " + PATH + " " + NONCE
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	nonceHex := hex.EncodeToString(nonce)
	msg := method + " " + u.Path + " " + nonceHex
	sig := c.DID.Sign([]byte(msg))

	req.Header.Set("X-Gitagentic-DID", c.DID.String())
	req.Header.Set("X-Gitagentic-Nonce", nonceHex)
	req.Header.Set("X-Gitagentic-Signature", hex.EncodeToString(sig))
	req.Header.Set("User-Agent", "gitagentic-cli/0.1.0")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var er struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(respBody, &er)
		if er.Error == "" {
			er.Error = strings.TrimSpace(string(respBody))
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, er.Error)
	}
	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// Convenience wrappers ─────────────────────────────────────────────────────

func (c *Client) Get(path string, out any) error          { return c.Do("GET", path, nil, out) }
func (c *Client) Post(path string, body, out any) error   { return c.Do("POST", path, body, out) }
