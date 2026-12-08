package connect

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type memoryVault struct {
	s    string
	fail bool
}

func (v *memoryVault) ReadConnection() (string, error) {
	if v.s == "" {
		return "", errors.New("absent")
	}
	return v.s, nil
}
func (v *memoryVault) WriteConnection(s string) error {
	if v.fail {
		return errors.New("vault")
	}
	v.s = s
	return nil
}
func (v *memoryVault) DeleteConnection() error { v.s = ""; return nil }
func TestApprovalStoredBeforeAckAndResume(t *testing.T) {
	v := &memoryVault{}
	saved := ""
	ack := 0
	starts := 0
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		w.Header().Set("Content-Type", "application/json")
		switch in["operation"] {
		case "start":
			starts++
			if !strings.Contains(v.s, in["verifier"]) {
				t.Error("verifier not persisted before network")
			}
			_ = json.NewEncoder(w).Encode(Result{State: "pending", Interval: 5, Code: Code(in["verifier"]), Expires: time.Now().Add(14 * time.Minute), URI: server.URL + "/account/companion/connect?request=" + in["request_id"]})
		case "poll":
			_ = json.NewEncoder(w).Encode(Result{State: "approved", Token: "fpc_" + strings.Repeat("A", 43), Account: "SYNTHETIC account"})
		case "ack":
			if saved == "" || !strings.Contains(v.s, `"completed":true`) {
				t.Error("ACK before durable save")
			}
			ack++
			_ = json.NewEncoder(w).Encode(Result{State: "acknowledged"})
		}
	}))
	defer server.Close()
	c := Client{Site: server.URL, Vault: v, SaveToken: func(s string) error { saved = s; return nil }}
	if e := c.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	if ack != 1 || starts != 1 || saved == "" {
		t.Fatal("missing authorization")
	}
	var record Record
	_ = json.Unmarshal([]byte(v.s), &record)
	if record.Verifier != "" || !record.Completed {
		t.Fatal("verifier retained after ACK")
	}
	if e := c.Resume(context.Background()); e != nil {
		t.Fatal(e)
	}
	if starts != 1 {
		t.Fatal("connected resume started a new request")
	}
}
func TestLostAckResumesWithoutNewToken(t *testing.T) {
	r := Record{ID: "17000000-0000-4000-8000-000000000001", Verifier: strings.Repeat("A", 43), Expires: time.Now().Add(time.Minute), Completed: true, Account: "SYNTHETIC"}
	b, _ := json.Marshal(r)
	v := &memoryVault{s: string(b)}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["operation"] != "ack" {
			t.Error("restart must retry ACK only")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"state":"acknowledged"}`))
	}))
	defer s.Close()
	c := Client{Site: s.URL, Vault: v, SaveToken: func(string) error { t.Fatal("unexpected token replacement"); return nil }}
	if e := c.Resume(context.Background()); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(v.s, "verifier") {
		t.Fatal("verifier not cleared")
	}
}
func TestNoRedirectAndNoRawHTTPError(t *testing.T) {
	hit := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer other.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer s.Close()
	c := Client{Site: s.URL}
	_, e := c.call(context.Background(), Record{}, "poll")
	if e == nil || e.Error() != "network" || hit {
		t.Fatal("redirect or unsafe error")
	}
}
func TestVaultFailurePreventsStart(t *testing.T) {
	c := Client{Site: "https://example.invalid", Vault: &memoryVault{fail: true}}
	if e := c.Start(context.Background()); e == nil || e.Error() != "vault" {
		t.Fatal("must fail before network")
	}
}
func TestCancelledAndExpiredRequestsForgetVerifier(t *testing.T) {
	for _, code := range []string{"access_denied", "expired_token"} {
		t.Run(code, func(t *testing.T) {
			v := &memoryVault{}
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(Result{Error: code})
			}))
			defer s.Close()
			c := Client{Site: s.URL, Vault: v}
			if e := c.Start(context.Background()); e != nil {
				t.Fatal(e)
			}
			if v.s != "" {
				t.Fatal("verifier retained")
			}
		})
	}
}

func TestOfflineExpiryAndShutdownRemainDistinct(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer s.Close()
	for _, shutdown := range []bool{false, true} {
		v := &memoryVault{}
		state := ""
		c := Client{Site: s.URL, Vault: v, Status: func(next, _ string) { state = next }}
		expires := time.Now().Add(50 * time.Millisecond)
		ctx, cancel := context.WithCancel(context.Background())
		if shutdown {
			expires = time.Now().Add(time.Minute)
			cancel()
		}
		if err := c.save(Record{ID: "17000000-0000-4000-8000-000000000001", Verifier: strings.Repeat("A", 43), Expires: expires}); err != nil {
			t.Fatal(err)
		}
		err := c.Resume(ctx)
		cancel()
		if shutdown {
			if !errors.Is(err, context.Canceled) || v.s == "" || state == "expired" {
				t.Fatal("shutdown must preserve the pending request for restart")
			}
		} else if err != nil || state != "expired" || v.s != "" {
			t.Fatal("offline deadline must expire and forget the request")
		}
	}
}

// The pairing code reaches the window before the browser opens, and it is the
// code the server returned (the one the website page shows).
func TestPendingCodeShownBeforeBrowserOpens(t *testing.T) {
	v := &memoryVault{}
	var events []string
	serverCode := ""
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		w.Header().Set("Content-Type", "application/json")
		switch in["operation"] {
		case "start":
			serverCode = Code(in["verifier"])
			_ = json.NewEncoder(w).Encode(Result{State: "pending", Interval: 5, Code: serverCode, Expires: time.Now().Add(14 * time.Minute), URI: server.URL + "/account/companion/connect?request=" + in["request_id"]})
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Result{Error: "access_denied"})
		}
	}))
	defer server.Close()
	c := Client{Site: server.URL, Vault: v, SaveToken: func(string) error { return nil },
		Open:   func(string) { events = append(events, "open") },
		Status: func(state, detail string) { events = append(events, state+":"+detail) }}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if e := c.Start(ctx); e != nil {
		t.Fatal(e)
	}
	if len(events) < 2 || events[0] != "pending:"+serverCode || events[1] != "open" || serverCode == "" {
		t.Fatalf("code must be reported before the browser opens, got %v", events)
	}
}

// Reproduce closing the browser and app, then clicking Connect while the
// automatically resumed request is still polling. No new pairing is needed.
func TestReopenResumedRequest(t *testing.T) {
	v := &memoryVault{}
	requests := make(chan struct{}, 1)
	opened := make(chan string, 4)
	pending := make(chan string, 4)
	ops := make(chan string, 8)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		ops <- in["operation"]
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Result{State: "pending", Code: Code(in["verifier"]), Expires: time.Now().Add(10 * time.Minute), URI: server.URL + "/account/companion/connect?request=" + in["request_id"]})
	}))
	defer server.Close()
	c := Client{Site: server.URL, Vault: v, OpenRequests: requests,
		Open: func(uri string) { opened <- uri },
		Status: func(state, detail string) {
			if state == "pending" {
				pending <- detail
			}
		}}
	run := func(resume bool) (context.CancelFunc, <-chan error) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			if resume {
				done <- c.Resume(ctx)
			} else {
				done <- c.Start(ctx)
			}
		}()
		t.Cleanup(func() { cancel() })
		return cancel, done
	}
	stop, done := run(false)
	first := receive(t, opened)
	code := receive(t, pending)
	requests <- struct{}{}
	if got := receive(t, opened); got != first {
		t.Fatal("reopen before restart changed request URL")
	}
	if got := receive(t, pending); got != code {
		t.Fatal("reopen before restart changed pairing code")
	}
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("shutdown: %v", err)
	}
	before, err := c.load()
	if err != nil {
		t.Fatal(err)
	}
	stop, done = run(true)
	if got := receive(t, pending); got != code {
		t.Fatal("pairing code changed on resume")
	}
	select {
	case <-opened:
		t.Fatal("background resume opened browser")
	default:
	}
	for i := 0; i < 2; i++ {
		requests <- struct{}{}
		if got := receive(t, opened); got != first {
			t.Fatal("reopen changed request URL")
		}
	}
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("shutdown: %v", err)
	}
	after, err := c.load()
	if err != nil || before.ID != after.ID || before.Verifier != after.Verifier {
		t.Fatal("reopen replaced persisted request")
	}
	if len(ops) != 2 || <-ops != "start" || <-ops != "start" {
		t.Fatal("reopen must not create extra HTTP traffic")
	}
}

func receive(t *testing.T, ch <-chan string) string {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for connection event")
		return ""
	}
}

func TestQueuedReopenRequiresValidatedPendingRequest(t *testing.T) {
	for _, state := range []string{"pending", "invalid_uri", "expired", "completed"} {
		t.Run(state, func(t *testing.T) {
			v := &memoryVault{}
			requests := make(chan struct{}, 1)
			requests <- struct{}{} // Click before the resumed start response arrives.
			r := Record{ID: "17000000-0000-4000-8000-000000000001", Verifier: strings.Repeat("A", 43), Expires: time.Now().Add(time.Minute), Completed: state == "completed", Account: "SYNTHETIC"}
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				out := Result{State: "pending", Code: Code(r.Verifier), Expires: r.Expires, URI: server.URL + "/account/companion/connect?request=" + r.ID}
				switch state {
				case "invalid_uri":
					out.URI = "https://example.invalid/"
				case "expired":
					out = Result{Error: "expired_token"}
				case "completed":
					out = Result{State: "acknowledged"}
				}
				_ = json.NewEncoder(w).Encode(out)
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			opens := 0
			c := Client{Site: server.URL, Vault: v, OpenRequests: requests, Open: func(uri string) {
				opens++
				if uri != server.URL+"/account/companion/connect?request="+r.ID {
					t.Error("unexpected browser destination")
				}
				cancel()
			}}
			if err := c.save(r); err != nil {
				t.Fatal(err)
			}
			err := c.Resume(ctx)
			if state == "pending" {
				if opens != 1 || !errors.Is(err, context.Canceled) {
					t.Fatalf("queued click lost: opens=%d, err=%v", opens, err)
				}
			} else if opens != 0 {
				t.Fatal("opened a non-pending or unvalidated request")
			}
		})
	}
}

func TestReopeningDoesNotResetPollTimer(t *testing.T) {
	requests := make(chan struct{}, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	clicksDone := make(chan struct{})
	go func() {
		defer close(clicksDone)
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case requests <- struct{}{}:
				default:
				}
			}
		}
	}()
	opens := 0
	if !wait(ctx, 50*time.Millisecond, requests, func() { opens++ }) {
		t.Error("clicks postponed polling until timeout")
	}
	cancel()
	<-clicksDone
	if opens == 0 {
		t.Fatal("no clicks handled during poll wait")
	}
}

// A PC clock minutes off must not block pairing: the server's expiry is read
// relative to its Date header. A server announcing more than 15 minutes is
// still refused, and the local deadline follows the server's remaining time.
func TestStartToleratesClockSkew(t *testing.T) {
	cases := []struct {
		name   string
		skew   time.Duration // server clock minus PC clock
		life   time.Duration // lifetime announced by the server
		date   bool
		accept bool
	}{
		{"pc behind 5 min", 5 * time.Minute, 15 * time.Minute, true, true},
		{"pc ahead 10 min", -10 * time.Minute, 15 * time.Minute, true, true},
		{"pc behind 2 h", 2 * time.Hour, 15 * time.Minute, true, true},
		{"no date header", 5 * time.Minute, 15 * time.Minute, false, true},
		{"server life too long", 0, 2 * time.Hour, true, false},
		{"already expired", 0, -time.Minute, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := &memoryVault{}
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var in map[string]string
				_ = json.NewDecoder(r.Body).Decode(&in)
				now := time.Now().Add(tc.skew).UTC()
				w.Header().Set("Content-Type", "application/json")
				if tc.date {
					w.Header().Set("Date", now.Format(http.TimeFormat))
				} else {
					w.Header()["Date"] = nil // suppress the automatic header
				}
				if in["operation"] != "start" {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Result{Error: "access_denied"})
					return
				}
				_ = json.NewEncoder(w).Encode(Result{State: "pending", Interval: 5, Code: Code(in["verifier"]), Expires: now.Add(tc.life), URI: server.URL + "/account/companion/connect?request=" + in["request_id"]})
			}))
			defer server.Close()
			var states []string
			c := Client{Site: server.URL, Vault: v, SaveToken: func(string) error { return nil },
				Status: func(state, _ string) { states = append(states, state) }}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			err := c.Start(ctx)
			if !tc.accept {
				if err == nil || err.Error() != "expiry_refused" {
					t.Fatalf("want expiry refusal, got %v (states %v)", err, states)
				}
				return
			}
			if err != nil || len(states) == 0 || states[0] != "pending" {
				t.Fatalf("want accepted pending request, got %v (states %v)", err, states)
			}
		})
	}
}

func TestLocalExpiryFollowsServerRemainingTime(t *testing.T) {
	received := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	budget := received.Add(15 * time.Minute)
	server := received.Add(-10 * time.Minute) // PC 10 min ahead
	got, ok := localExpiry(Result{Expires: server.Add(5 * time.Minute), ServerTime: server, Received: received}, budget)
	if !ok || !got.Equal(received.Add(5*time.Minute)) {
		t.Fatalf("got %v %v", got, ok)
	}
	got, ok = localExpiry(Result{Expires: server.Add(20 * time.Minute), Received: received}, budget)
	if !ok || !got.Equal(budget) {
		t.Fatalf("without Date header keep the local budget, got %v %v", got, ok)
	}
}

// A site URL typed with capitals still matches the server's lower-case page,
// and a different origin is reported as site_mismatch, not a generic failure.
func TestStartSiteMatchNamesItsRefusal(t *testing.T) {
	for _, tc := range []struct {
		name, host string
		want       string
	}{{"capitals", "", ""}, {"other origin", "https://example.invalid", "site_mismatch"}} {
		t.Run(tc.name, func(t *testing.T) {
			v := &memoryVault{}
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var in map[string]string
				_ = json.NewDecoder(r.Body).Decode(&in)
				w.Header().Set("Content-Type", "application/json")
				if in["operation"] != "start" {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Result{Error: "access_denied"})
					return
				}
				origin := strings.ToLower(server.URL)
				if tc.host != "" {
					origin = tc.host
				}
				_ = json.NewEncoder(w).Encode(Result{State: "pending", Interval: 5, Code: Code(in["verifier"]), Expires: time.Now().Add(14 * time.Minute), URI: origin + "/account/companion/connect?request=" + in["request_id"]})
			}))
			defer server.Close()
			c := Client{Site: strings.Replace(server.URL, "http://", "HTTP://", 1), Vault: v, SaveToken: func(string) error { return nil }}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			err := c.Start(ctx)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || err.Error() != tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestLibelleAppareil(t *testing.T) {
	if got := LibelleAppareil("windows"); got != "Windows PC" {
		t.Fatalf("windows : %q", got)
	}
	if got := LibelleAppareil("linux"); got != "Linux PC" {
		t.Fatalf("linux : %q", got)
	}
}
