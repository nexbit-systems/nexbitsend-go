// Package nexbitsend is the official Go client for Nexbit Send: send email,
// manage domains, templates, audiences, broadcasts, suppressions, webhooks and
// inbound mail, and verify webhook signatures. Standard library only.
//
//	c, err := nexbitsend.New(nexbitsend.Config{APIKey: os.Getenv("NEXBIT_SEND_API_KEY")})
//	res, err := c.Messages.Send(ctx, &nexbitsend.SendParams{From: "orders@kolade.example", To: []string{"ada@example.com"}, Subject: "Hi", Text: "Hello"})
package nexbitsend

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version of this library.
const Version = "0.1.0"

// DefaultBaseURL is the Send API address.
const DefaultBaseURL = "https://api.send.getnexbit.com"

// Config configures a Client. Zero values take the defaults.
type Config struct {
	// APIKey is nbk_live_... or nbk_test_...; empty reads NEXBIT_SEND_API_KEY.
	APIKey string
	// BaseURL defaults to NEXBIT_SEND_API_URL or DefaultBaseURL.
	BaseURL string
	// Timeout per attempt (default 30 s).
	Timeout time.Duration
	// MaxRetries for 429, 5xx and network errors (default 2; set NoRetries to turn them off).
	MaxRetries int
	NoRetries  bool
	// Account acts on a sub-account (acc_...) with a parent key that has full_access.
	Account string
	// HTTPClient defaults to a client without its own timeout (Timeout applies per attempt).
	HTTPClient *http.Client
}

// Client talks to the Send API. Safe for concurrent use.
type Client struct {
	baseURL    string
	apiKey     string
	timeout    time.Duration
	maxRetries int
	account    string
	hc         *http.Client
	// backoff is the base retry delay (tests set it to 0).
	backoff time.Duration
	sleep   func(context.Context, time.Duration) error

	Messages     *MessagesService
	Domains      *DomainsService
	Templates    *TemplatesService
	Audiences    *AudiencesService
	Contacts     *ContactsService
	Broadcasts   *BroadcastsService
	Suppressions *SuppressionsService
	Webhooks     *WebhooksService
	Inbound      *InboundService
	Stats        *StatsService
}

// New returns a Client.
func New(cfg Config) (*Client, error) {
	key := cfg.APIKey
	if key == "" {
		key = os.Getenv("NEXBIT_SEND_API_KEY")
	}
	if key == "" {
		return nil, errors.New("nexbitsend: an API key is required (Config.APIKey or NEXBIT_SEND_API_KEY)")
	}
	base := cfg.BaseURL
	if base == "" {
		base = os.Getenv("NEXBIT_SEND_API_URL")
	}
	if base == "" {
		base = DefaultBaseURL
	}
	if _, err := url.Parse(base); err != nil {
		return nil, fmt.Errorf("nexbitsend: bad base URL: %w", err)
	}
	c := &Client{
		baseURL:    strings.TrimRight(base, "/"),
		apiKey:     key,
		timeout:    cfg.Timeout,
		maxRetries: cfg.MaxRetries,
		account:    cfg.Account,
		hc:         cfg.HTTPClient,
		backoff:    500 * time.Millisecond,
		sleep:      sleepCtx,
	}
	if c.timeout <= 0 {
		c.timeout = 30 * time.Second
	}
	if cfg.NoRetries {
		c.maxRetries = 0
	} else if c.maxRetries <= 0 {
		c.maxRetries = 2
	}
	if c.hc == nil {
		c.hc = &http.Client{}
	}
	c.Messages = &MessagesService{c}
	c.Domains = &DomainsService{c}
	c.Templates = &TemplatesService{c}
	c.Audiences = &AudiencesService{c}
	c.Contacts = &ContactsService{c}
	c.Broadcasts = &BroadcastsService{c}
	c.Suppressions = &SuppressionsService{c}
	c.Webhooks = &WebhooksService{c}
	c.Inbound = &InboundService{Routes: &InboundRoutesService{c}, Messages: &InboundMessagesService{c}}
	c.Stats = &StatsService{c}
	return c, nil
}

// RequestOption changes one request.
type RequestOption func(*reqOpts)

type reqOpts struct {
	idempotencyKey string
	account        string
}

// WithIdempotencyKey sets the Idempotency-Key of a POST. Sends get a random one when you leave it out.
func WithIdempotencyKey(k string) RequestOption { return func(o *reqOpts) { o.idempotencyKey = k } }

// WithAccount acts on a sub-account for this request.
func WithAccount(acc string) RequestOption { return func(o *reqOpts) { o.account = acc } }

// Error is any error answered by the Send API (CONTRACTS 11.2). Code is stable; Message is safe to show people.
type Error struct {
	Status     int           `json:"-"`
	Type       string        `json:"type"`
	Code       string        `json:"code"`
	Message    string        `json:"message"`
	Param      string        `json:"param,omitempty"`
	RequestID  string        `json:"request_id,omitempty"`
	RetryAfter time.Duration `json:"-"`
}

func (e *Error) Error() string {
	if e.Param != "" {
		return fmt.Sprintf("nexbitsend: %d %s/%s (%s): %s", e.Status, e.Type, e.Code, e.Param, e.Message)
	}
	return fmt.Sprintf("nexbitsend: %d %s/%s: %s", e.Status, e.Type, e.Code, e.Message)
}

// IsCode reports whether err is a Send API error with this code.
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// NewIdempotencyKey returns a random key.
func NewIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// parseRetryAfter reads delta seconds or an HTTP date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		return time.Duration(n) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

type call struct {
	method     string
	path       string
	query      url.Values
	body       any
	idempotent bool
	raw        bool
	opts       []RequestOption
}

func (c *Client) do(ctx context.Context, cl call, out any) error {
	var o reqOpts
	for _, f := range cl.opts {
		f(&o)
	}
	var payload []byte
	if cl.body != nil {
		var err error
		if payload, err = json.Marshal(cl.body); err != nil {
			return fmt.Errorf("nexbitsend: encode request: %w", err)
		}
	}
	key := o.idempotencyKey
	if key == "" && cl.idempotent {
		key = NewIdempotencyKey()
	}
	retryable := cl.method == http.MethodGet || cl.method == http.MethodDelete || cl.method == http.MethodPatch || key != ""
	u := c.baseURL + cl.path
	if len(cl.query) > 0 {
		u += "?" + cl.query.Encode()
	}
	acc := o.account
	if acc == "" {
		acc = c.account
	}
	for attempt := 0; ; attempt++ {
		actx, cancel := context.WithTimeout(ctx, c.timeout)
		var rd io.Reader
		if payload != nil {
			rd = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(actx, cl.method, u, rd)
		if err != nil {
			cancel()
			return fmt.Errorf("nexbitsend: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "nexbit-send-go/"+Version)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		if acc != "" {
			req.Header.Set("Nexbit-Account", acc)
		}
		res, err := c.hc.Do(req)
		if err != nil {
			cancel()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if retryable && attempt < c.maxRetries {
				if err := c.sleep(ctx, c.delay(attempt)); err != nil {
					return err
				}
				continue
			}
			return &ConnectionError{Err: err, TimedOut: errors.Is(err, context.DeadlineExceeded)}
		}
		data, rerr := io.ReadAll(io.LimitReader(res.Body, 50<<20))
		res.Body.Close()
		cancel()
		if rerr != nil {
			if retryable && attempt < c.maxRetries {
				if err := c.sleep(ctx, c.delay(attempt)); err != nil {
					return err
				}
				continue
			}
			return &ConnectionError{Err: rerr}
		}
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			if out == nil || len(data) == 0 {
				return nil
			}
			if cl.raw {
				if p, ok := out.(*[]byte); ok {
					*p = data
					return nil
				}
			}
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("nexbitsend: decode response: %w", err)
			}
			return nil
		}
		ra, hasRA := parseRetryAfter(res.Header.Get("Retry-After"), time.Now())
		if (res.StatusCode == 429 || res.StatusCode >= 500) && retryable && attempt < c.maxRetries {
			d := c.delay(attempt)
			if hasRA {
				d = min(ra, time.Minute)
			}
			if err := c.sleep(ctx, d); err != nil {
				return err
			}
			continue
		}
		return toError(res, data, ra)
	}
}

func (c *Client) delay(attempt int) time.Duration {
	base := float64(c.backoff) * math.Pow(2, float64(attempt))
	d := time.Duration(base/2 + mrand.Float64()*base/2)
	return min(d, 8*time.Second)
}

func toError(res *http.Response, data []byte, ra time.Duration) *Error {
	var env struct {
		Error *Error `json:"error"`
	}
	_ = json.Unmarshal(data, &env)
	e := env.Error
	if e == nil {
		e = &Error{}
	}
	e.Status = res.StatusCode
	e.RetryAfter = ra
	if e.Type == "" {
		if res.StatusCode >= 500 {
			e.Type = "internal"
		} else {
			e.Type = "invalid_request"
		}
	}
	if e.Code == "" {
		e.Code = "http_" + strconv.Itoa(res.StatusCode)
	}
	if e.Message == "" {
		e.Message = "Nexbit Send answered " + strconv.Itoa(res.StatusCode)
	}
	return e
}

// ConnectionError means the request got no answer (network failure or timeout).
type ConnectionError struct {
	Err      error
	TimedOut bool
}

func (e *ConnectionError) Error() string {
	return "nexbitsend: could not reach the API: " + e.Err.Error()
}
func (e *ConnectionError) Unwrap() error { return e.Err }
