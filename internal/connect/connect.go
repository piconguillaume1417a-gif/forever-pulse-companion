// Package connect implements browser approval with bounded polling. Credentials
// remain in the Windows vault; HTTP errors are never echoed (they may be HTML).
package connect

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	"wowsync/internal/secret"
	"wowsync/internal/sender"
)

type Vault interface {
	ReadConnection() (string, error)
	WriteConnection(string) error
	DeleteConnection() error
}
type Record struct {
	ID        string    `json:"id"`
	Verifier  string    `json:"verifier,omitempty"`
	Expires   time.Time `json:"expires"`
	Account   string    `json:"account,omitempty"`
	Completed bool      `json:"completed,omitempty"`
}
type Result struct {
	State          string    `json:"state"`
	Error          string    `json:"error"`
	Interval       int       `json:"interval"`
	Expires        time.Time `json:"expires_at"`
	URI            string    `json:"verification_uri"`
	Code           string    `json:"user_code"`
	Token          string    `json:"token"`
	Account        string    `json:"account"`
	InstallationID string    `json:"installation_id"`
	// Received is the local time the response arrived and ServerTime the
	// server's HTTP Date header (zero when absent or unreadable). Together they
	// turn the server's absolute expiry into a remaining duration, so a PC
	// clock that is minutes off cannot reject a valid request.
	Received   time.Time `json:"-"`
	ServerTime time.Time `json:"-"`
}

// maxRequestLife bounds how long a server-announced request may live,
// whatever the clocks say (the server uses 15 minutes).
const maxRequestLife = 15*time.Minute + 30*time.Second

// localExpiry converts the server's expiry into local time. Without a usable
// Date header it keeps the local budget: the server still enforces its own
// expiry and answers expired_token when it is reached.
func localExpiry(out Result, budget time.Time) (time.Time, bool) {
	if out.Expires.IsZero() {
		return time.Time{}, false
	}
	if out.ServerTime.IsZero() {
		return budget, true
	}
	remaining := out.Expires.Sub(out.ServerTime)
	if remaining <= 0 || remaining > maxRequestLife {
		return time.Time{}, false
	}
	return minTime(budget, out.Received.Add(remaining)), true
}
type Client struct {
	Site      string
	HTTP      *http.Client
	Vault     Vault
	SaveToken func(string) error
	Open      func(string)
	Status    func(state, detail string)
	// OpenRequests asks the active attempt to reopen its validated browser page.
	// The UI sends on a buffered channel; it must not close it during an attempt.
	OpenRequests <-chan struct{}
}

func (c *Client) report(state, detail string) {
	if c.Status != nil {
		c.Status(state, detail)
	}
}
func (c *Client) load() (Record, error) {
	s, e := c.Vault.ReadConnection()
	if e != nil {
		return Record{}, e
	}
	var r Record
	e = json.Unmarshal([]byte(s), &r)
	return r, e
}
func (c *Client) save(r Record) error {
	b, e := json.Marshal(r)
	if e != nil {
		return e
	}
	return c.Vault.WriteConnection(string(b))
}
func Code(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return strings.ToUpper(hex.EncodeToString(h[:4]))
}
func (c *Client) call(ctx context.Context, r Record, operation string) (Result, error) {
	endpoint, e := sender.CibleRoute(c.Site, "/api/companion/device")
	if e != nil {
		return Result{}, errors.New("invalid_site")
	}
	b, _ := json.Marshal(map[string]string{"operation": operation, "request_id": r.ID, "verifier": r.Verifier, "label": LibelleAppareil(runtime.GOOS)})
	req, e := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(b))
	if e != nil {
		return Result{}, errors.New("network")
	}
	req.Header.Set("Content-Type", "application/json")
	hc := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if c.HTTP != nil {
		*hc = *c.HTTP
		hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		hc.Timeout = 15 * time.Second
	}
	resp, e := hc.Do(req)
	if e != nil {
		return Result{}, errors.New("network")
	}
	defer resp.Body.Close()
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") || resp.StatusCode >= 500 || resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return Result{}, errors.New("network")
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if e != nil || len(raw) > 4096 {
		return Result{}, errors.New("network")
	}
	var out Result
	if json.Unmarshal(raw, &out) != nil {
		return out, errors.New("network")
	}
	out.Received = time.Now()
	if d, e := http.ParseTime(resp.Header.Get("Date")); e == nil {
		out.ServerTime = d
	}
	if resp.StatusCode == 404 {
		return out, errors.New("unavailable")
	}
	if out.Error == "" && resp.StatusCode != 200 {
		return out, errors.New("network")
	}
	return out, nil
}

func (c *Client) Resume(ctx context.Context) error {
	r, e := c.load()
	if e != nil {
		return nil
	}
	if r.Verifier == "" {
		if r.Completed {
			c.report("connected", r.Account)
		}
		return nil
	}
	return c.run(ctx, r, false)
}
func (c *Client) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r, e := c.load(); e == nil && r.Verifier != "" && time.Now().Before(r.Expires) {
		return c.run(ctx, r, true)
	}
	var id [16]byte
	var v [32]byte
	if _, e := rand.Read(id[:]); e != nil {
		return e
	}
	if _, e := rand.Read(v[:]); e != nil {
		return e
	}
	id[6] = (id[6] & 15) | 64
	id[8] = (id[8] & 63) | 128
	r := Record{ID: fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:]), Verifier: base64.RawURLEncoding.EncodeToString(v[:]), Expires: time.Now().Add(15 * time.Minute)}
	// Persist BEFORE start so a lost response/restart repeats the same request.
	if e := c.save(r); e != nil {
		return errors.New("vault")
	}
	return c.run(ctx, r, true)
}
func (c *Client) Cancel(ctx context.Context) error {
	r, e := c.load()
	if e != nil || r.Verifier == "" {
		return nil
	}
	out, e := c.call(ctx, r, "cancel")
	if e != nil {
		c.report("network", "")
		return e
	}
	if out.State != "cancelled" && out.Error != "expired_token" && out.Error != "access_denied" {
		return errors.New("unavailable")
	}
	if e = c.Vault.DeleteConnection(); e != nil {
		return errors.New("vault")
	}
	c.report("cancelled", "")
	return nil
}
func wait(ctx context.Context, d time.Duration, requests <-chan struct{}, reopen func()) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
			return true
		case _, ok := <-requests:
			if !ok {
				requests = nil
				continue
			}
			if ctx.Err() == nil {
				reopen()
			}
		}
	}
}
func (c *Client) run(ctx context.Context, r Record, open bool) error {
	ctx, cancel := context.WithDeadline(ctx, r.Expires)
	defer cancel()
	interval := 5 * time.Second
	started := false
	validatedURI := ""
	reopen := func() {
		if r.Completed || !time.Now().Before(r.Expires) {
			return
		}
		if validatedURI == "" {
			open = true // A click during a network failure waits for validation.
			return
		}
		c.report("pending", Code(r.Verifier))
		if c.Open != nil {
			c.Open(validatedURI)
		}
	}
	for time.Now().Before(r.Expires) {
		if ctx.Err() != nil {
			if !time.Now().Before(r.Expires) {
				break
			}
			return ctx.Err()
		}
		op := "poll"
		if !started {
			op = "start"
		}
		if r.Completed {
			op = "ack"
		}
		out, e := c.call(ctx, r, op)
		if e != nil {
			c.report(e.Error(), "")
			if !wait(ctx, interval, c.OpenRequests, reopen) {
				if !time.Now().Before(r.Expires) {
					break
				}
				return ctx.Err()
			}
			interval = min(60*time.Second, interval*2)
			continue
		}
		switch out.Error {
		case "access_denied", "expired_token", "invalid_request":
			// An ACK may have committed before its response was lost. The credential
			// was durably saved first, so completed records can safely finish locally.
			if r.Completed && out.Error == "invalid_request" {
				r.Verifier = ""
				if e = c.save(r); e != nil {
					return errors.New("vault")
				}
				c.report("connected", r.Account)
				return nil
			}
			_ = c.Vault.DeleteConnection()
			c.report(map[string]string{"access_denied": "cancelled", "expired_token": "expired", "invalid_request": "expired"}[out.Error], "")
			return nil
		case "authorization_pending", "slow_down":
			if out.Interval < 5 || out.Interval > 60 {
				return errors.New("bad_interval")
			}
			interval = time.Duration(out.Interval) * time.Second
			c.report("pending", Code(r.Verifier))
		case "":
			if op == "start" {
				expected := strings.TrimRight(c.Site, "/") + "/account/companion/connect?request=" + r.ID
				u, e := url.Parse(out.URI)
				expires, ok := localExpiry(out, r.Expires)
				// Each refusal has its own name: it reaches the log (never the
				// response body), so a report says which check failed.
				switch {
				case e != nil || !strings.EqualFold(u.String(), expected):
					return errors.New("site_mismatch")
				case out.Code != Code(r.Verifier):
					return errors.New("code_mismatch")
				case !ok:
					return errors.New("expiry_refused")
				}
				r.Expires = expires
				if e = c.save(r); e != nil {
					return errors.New("vault")
				}
				started = true
				validatedURI = expected
				// The code is on screen before the browser takes the focus, so the
				// holder can compare it with the page as soon as the page appears.
				c.report("pending", out.Code)
				if open && c.Open != nil {
					c.Open(expected)
					open = false
				}
			} else if op == "ack" && out.State == "acknowledged" {
				r.Verifier = ""
				if e = c.save(r); e != nil {
					return errors.New("vault")
				}
				c.report("connected", r.Account)
				return nil
			} else if op == "poll" && out.State == "approved" {
				if _, ok := secret.Normalise(out.Token); !ok || out.Account == "" || len(out.Account) > 254 {
					return errors.New("bad_token")
				}
				if e = c.SaveToken(out.Token); e != nil {
					return errors.New("vault")
				}
				r.Completed = true
				r.Account = out.Account
				if e = c.save(r); e != nil {
					return errors.New("vault")
				}
				continue // acknowledge only after both vault writes succeeded
			} else {
				return errors.New("unexpected_state")
			}
		default:
			return errors.New("unexpected_error")
		}
		if !wait(ctx, interval, c.OpenRequests, reopen) {
			if time.Now().After(r.Expires) {
				break
			}
			return ctx.Err()
		}
	}
	_ = c.Vault.DeleteConnection()
	c.report("expired", "")
	return nil
}
func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// LibelleAppareil : nom de l'installation montré sur la page du compte du site
// (« Windows PC » inchangé sous Windows).
func LibelleAppareil(goos string) string {
	if goos == "windows" {
		return "Windows PC"
	}
	return "Linux PC"
}
