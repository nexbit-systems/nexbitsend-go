package nexbitsend

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SignatureHeader carries t=<unix>,v1=<hex>[,v1=<hex>].
const SignatureHeader = "Nexbit-Signature"

// DefaultTolerance is the accepted clock difference for webhook timestamps.
const DefaultTolerance = 5 * time.Minute

// Webhook verification errors.
var (
	ErrWebhookMalformed = errors.New("nexbitsend: malformed Nexbit-Signature header")
	ErrWebhookExpired   = errors.New("nexbitsend: webhook timestamp outside the tolerance")
	ErrWebhookNoMatch   = errors.New("nexbitsend: no signature matches the webhook secret")
)

// WebhookEvent is an event delivered to your endpoint (CONTRACTS 11.6).
type WebhookEvent struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt string          `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

// VerifyWebhook checks header against the raw body with any of secrets (whsec_...; pass the old and new secret while
// rotating) and returns the decoded event. now is usually time.Now(); tolerance 0 means DefaultTolerance.
func VerifyWebhook(body []byte, header string, now time.Time, tolerance time.Duration, secrets ...string) (*WebhookEvent, error) {
	if tolerance <= 0 {
		tolerance = DefaultTolerance
	}
	if header == "" || len(header) > 4096 {
		return nil, ErrWebhookMalformed
	}
	ts := int64(-1)
	var sigs [][]byte
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return nil, ErrWebhookMalformed
		}
		switch k {
		case "t":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				return nil, ErrWebhookMalformed
			}
			ts = n
		case "v1":
			b, err := hex.DecodeString(v)
			if err != nil || len(b) != sha256.Size {
				return nil, ErrWebhookMalformed
			}
			sigs = append(sigs, b)
		}
	}
	if ts < 0 || len(sigs) == 0 {
		return nil, ErrWebhookMalformed
	}
	if d := now.Sub(time.Unix(ts, 0)); d > tolerance || d < -tolerance {
		return nil, ErrWebhookExpired
	}
	for _, s := range secrets {
		if s == "" {
			continue
		}
		m := hmac.New(sha256.New, []byte(s))
		m.Write([]byte(strconv.FormatInt(ts, 10)))
		m.Write([]byte{'.'})
		m.Write(body)
		want := m.Sum(nil)
		for _, sig := range sigs {
			if hmac.Equal(sig, want) {
				var ev WebhookEvent
				if err := json.Unmarshal(body, &ev); err != nil {
					return nil, err
				}
				return &ev, nil
			}
		}
	}
	return nil, ErrWebhookNoMatch
}

// WebhookHandler verifies each delivery (body up to 1 MiB) and calls fn; bad signatures get 400, an error from fn 500
// (Send retries), success 204. Store ev.ID and skip events you have already handled: deliveries can repeat.
func WebhookHandler(fn func(r *http.Request, ev *WebhookEvent) error, secrets ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		ev, err := VerifyWebhook(body, r.Header.Get(SignatureHeader), time.Now(), 0, secrets...)
		if err != nil {
			http.Error(w, "bad signature", http.StatusBadRequest)
			return
		}
		if err := fn(r, ev); err != nil {
			http.Error(w, "handler failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
