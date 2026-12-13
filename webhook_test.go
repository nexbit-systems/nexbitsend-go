package nexbitsend

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type vector struct {
	Secret    string `json:"secret"`
	OldSecret string `json:"old_secret"`
	Timestamp int64  `json:"timestamp"`
	Body      string `json:"body"`
	Header    string `json:"header"`
}

// The vector was made with the service's own signer (pkg/whsig); every Send SDK checks it.
func loadVector(t *testing.T) vector {
	t.Helper()
	b, err := os.ReadFile("testdata/send-webhook-vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vector
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestVerifyWebhook(t *testing.T) {
	v := loadVector(t)
	at := time.Unix(v.Timestamp, 0)
	ev, err := VerifyWebhook([]byte(v.Body), v.Header, at, 0, v.Secret)
	if err != nil || ev.Type != "message.delivered" || ev.ID != "evt_01jd8x6x6p3v1k4m7q9r2s5t8w" {
		t.Fatalf("%+v %v", ev, err)
	}
	if _, err := VerifyWebhook([]byte(v.Body), v.Header, at.Add(299*time.Second), 0, "whsec_other", v.OldSecret); err != nil {
		t.Fatal("old secret during rotation:", err)
	}
	tests := []struct {
		name   string
		body   string
		header string
		now    time.Time
		secret string
		want   error
	}{
		{"changed body", strings.Replace(v.Body, "ada@", "eve@", 1), v.Header, at, v.Secret, ErrWebhookNoMatch},
		{"wrong secret", v.Body, v.Header, at, "whsec_wrong", ErrWebhookNoMatch},
		{"too old", v.Body, v.Header, at.Add(301 * time.Second), v.Secret, ErrWebhookExpired},
		{"too new", v.Body, v.Header, at.Add(-301 * time.Second), v.Secret, ErrWebhookExpired},
		{"empty header", v.Body, "", at, v.Secret, ErrWebhookMalformed},
		{"no signature", v.Body, "t=1764439445", at, v.Secret, ErrWebhookMalformed},
		{"short signature", v.Body, "t=1764439445,v1=abcd", at, v.Secret, ErrWebhookMalformed},
		{"negative t", v.Body, "t=-1,v1=" + strings.Repeat("0", 64), at, v.Secret, ErrWebhookMalformed},
		{"part without =", v.Body, v.Header + ",junk", at, v.Secret, ErrWebhookMalformed},
		{"huge header", v.Body, strings.Repeat("a", 5000), at, v.Secret, ErrWebhookMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := VerifyWebhook([]byte(tt.body), tt.header, tt.now, 0, tt.secret); !errors.Is(err, tt.want) {
				t.Fatalf("got %v want %v", err, tt.want)
			}
		})
	}
}

func FuzzVerifyWebhook(f *testing.F) {
	f.Add("t=1764439445,v1=a0923649171b6acc5e2e2285d5cb6f16edce68745bea7753fc125e204974e27d", []byte(`{}`))
	f.Add("t=,v1=", []byte(""))
	f.Add(",,,", []byte("x"))
	f.Fuzz(func(t *testing.T, header string, body []byte) {
		_, _ = VerifyWebhook(body, header, time.Unix(1764439445, 0), 0, "whsec_x")
	})
}

func TestWebhookHandler(t *testing.T) {
	v := loadVector(t)
	var got string
	h := WebhookHandler(func(_ *http.Request, ev *WebhookEvent) error { got = ev.ID; return nil }, v.Secret)
	// The handler checks against the real clock, so sign a fresh delivery the same way the service does.
	now := time.Now()
	header := signForTest(v.Secret, now.Unix(), []byte(v.Body))
	req := httptest.NewRequest("POST", "/hooks/nexbit", strings.NewReader(v.Body))
	req.Header.Set(SignatureHeader, header)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 204 || got == "" {
		t.Fatalf("code %d", w.Code)
	}
	req = httptest.NewRequest("POST", "/hooks/nexbit", strings.NewReader(v.Body))
	req.Header.Set(SignatureHeader, v.Header) // stale timestamp
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("code %d", w.Code)
	}
}
