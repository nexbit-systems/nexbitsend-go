package nexbitsend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type seen struct {
	Method, URL string
	Header      http.Header
	Body        string
}

type answer struct {
	status  int
	body    string
	headers map[string]string
	hang    bool
}

type fake struct {
	mu   sync.Mutex
	seen []seen
	q    []answer
	srv  *httptest.Server
}

func newFake(t *testing.T, answers ...answer) (*fake, *Client) {
	t.Helper()
	f := &fake{q: answers}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.seen = append(f.seen, seen{r.Method, r.URL.RequestURI(), r.Header.Clone(), string(b)})
		a := answer{status: 404, body: `{"error":{"type":"not_found","code":"none_queued","message":"none"}}`}
		if len(f.q) > 0 {
			a, f.q = f.q[0], f.q[1:]
		}
		f.mu.Unlock()
		if a.hang {
			<-r.Context().Done()
			return
		}
		for k, v := range a.headers {
			w.Header().Set(k, v)
		}
		if a.status == 0 {
			a.status = 200
		}
		w.WriteHeader(a.status)
		_, _ = io.WriteString(w, a.body)
	}))
	t.Cleanup(f.srv.Close)
	c, err := New(Config{APIKey: "nbk_test_abc", BaseURL: f.srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	c.backoff = 0
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return f, c
}

const accepted = `{"id":"msg_1","object":"message","status":"queued","recipients":[{"id":"rcp_1","address":"ada@example.test","status":"queued"}]}`
const busy = `{"error":{"type":"rate_limited","code":"rate_limited","message":"Slow down","request_id":"req_7"}}`

func TestSend(t *testing.T) {
	f, c := newFake(t, answer{status: 202, body: accepted})
	res, err := c.Messages.Send(context.Background(), &SendParams{From: "Kolade <hi@kolade.example>", To: []string{"ada@example.test"}, Subject: "Hi", Text: "Hello", TrackOpens: Bool(false)})
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != "msg_1" || res.Recipients[0].Status != "queued" {
		t.Fatalf("result %+v", res)
	}
	s := f.seen[0]
	if s.Method != "POST" || s.URL != "/v1/messages" {
		t.Fatalf("%s %s", s.Method, s.URL)
	}
	if s.Header.Get("Authorization") != "Bearer nbk_test_abc" || !strings.HasPrefix(s.Header.Get("User-Agent"), "nexbit-send-go/") || len(s.Header.Get("Idempotency-Key")) < 16 {
		t.Fatalf("headers %v", s.Header)
	}
	var body map[string]any
	_ = json.Unmarshal([]byte(s.Body), &body)
	if body["from"] != "Kolade <hi@kolade.example>" || body["track_opens"] != false || body["cc"] != nil {
		t.Fatalf("body %s", s.Body)
	}
}

func TestRetries(t *testing.T) {
	tests := []struct {
		name     string
		answers  []answer
		wantErr  string
		wantSeen int
	}{
		{"503 then ok, same key", []answer{{status: 503, body: `{}`}, {status: 202, body: accepted}}, "", 2},
		{"429 honours Retry-After", []answer{{status: 429, body: busy, headers: map[string]string{"Retry-After": "1"}}, {status: 202, body: accepted}}, "", 2},
		{"gives up after 2 retries", []answer{{status: 429, body: busy}, {status: 429, body: busy}, {status: 429, body: busy}}, "rate_limited", 3},
		{"no retry on 422", []answer{{status: 422, body: `{"error":{"type":"invalid_request","code":"missing_field","message":"The field \"to\" is required.","param":"to"}}`}}, "missing_field", 1},
		{"non-JSON error", []answer{{status: 400, body: "<html>"}}, "http_400", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, c := newFake(t, tt.answers...)
			var slept []time.Duration
			c.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
			_, err := c.Messages.Send(context.Background(), &SendParams{From: "a@b.example", To: []string{"c@d.example"}, Text: "x"})
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && !IsCode(err, tt.wantErr) {
				t.Fatalf("err %v", err)
			}
			if len(f.seen) != tt.wantSeen {
				t.Fatalf("seen %d", len(f.seen))
			}
			for _, s := range f.seen[1:] {
				if s.Header.Get("Idempotency-Key") != f.seen[0].Header.Get("Idempotency-Key") {
					t.Fatal("retry changed the Idempotency-Key")
				}
			}
			if strings.Contains(tt.name, "Retry-After") && (len(slept) != 1 || slept[0] != time.Second) {
				t.Fatalf("slept %v", slept)
			}
		})
	}
}

func TestErrorFields(t *testing.T) {
	_, c := newFake(t, answer{status: 429, body: busy, headers: map[string]string{"Retry-After": "3"}})
	c.maxRetries = 0
	_, err := c.Messages.Get(context.Background(), "msg_1")
	var e *Error
	if !errors.As(err, &e) || e.Status != 429 || e.Type != "rate_limited" || e.RequestID != "req_7" || e.RetryAfter != 3*time.Second {
		t.Fatalf("%#v", err)
	}
	if !strings.Contains(e.Error(), "429 rate_limited/rate_limited") {
		t.Fatal(e.Error())
	}
}

func TestPOSTWithoutKeyIsNotRetried(t *testing.T) {
	f, c := newFake(t, answer{status: 503, body: `{}`}, answer{status: 200, body: `{}`})
	_, err := c.Messages.Cancel(context.Background(), "msg_1")
	if err == nil || len(f.seen) != 1 {
		t.Fatalf("err %v seen %d", err, len(f.seen))
	}
}

func TestTimeout(t *testing.T) {
	_, c := newFake(t, answer{hang: true})
	c.timeout = 50 * time.Millisecond
	c.maxRetries = 0
	_, err := c.Messages.Get(context.Background(), "msg_1")
	var ce *ConnectionError
	if !errors.As(err, &ce) || !ce.TimedOut {
		t.Fatalf("%#v", err)
	}
}

func TestOptions(t *testing.T) {
	f, c := newFake(t, answer{status: 202, body: accepted})
	_, err := c.Messages.Send(context.Background(), &SendParams{From: "a@b.example", To: []string{"c@d.example"}, Text: "x"}, WithIdempotencyKey("order-42"), WithAccount("acc_9"))
	if err != nil {
		t.Fatal(err)
	}
	if f.seen[0].Header.Get("Idempotency-Key") != "order-42" || f.seen[0].Header.Get("Nexbit-Account") != "acc_9" {
		t.Fatalf("%v", f.seen[0].Header)
	}
}

func TestBatch(t *testing.T) {
	f, c := newFake(t, answer{status: 202, body: `{"object":"list","data":[` + accepted + `,` + strings.Replace(accepted, "msg_1", "msg_2", 1) + `]}`})
	res, err := c.Messages.Batch(context.Background(), []SendParams{
		{From: "a@b.example", To: []string{"ada@example.test"}, TemplateID: "welcome", TemplateData: map[string]any{"first_name": "Ada"}},
		{From: "a@b.example", To: []string{"bisi@example.test"}, TemplateID: "welcome", TemplateData: map[string]any{"first_name": "Bisi"}},
	})
	if err != nil || len(res) != 2 || res[1].ID != "msg_2" {
		t.Fatalf("%v %v", res, err)
	}
	if !strings.Contains(f.seen[0].Body, `"first_name":"Bisi"`) || !strings.HasPrefix(f.seen[0].Body, `{"messages":[`) {
		t.Fatal(f.seen[0].Body)
	}
}

func TestPagination(t *testing.T) {
	f, c := newFake(t,
		answer{body: `{"data":[{"id":"msg_1"},{"id":"msg_2"}],"has_more":true,"next_cursor":"c2"}`},
		answer{body: `{"data":[{"id":"msg_3"}],"has_more":false}`},
	)
	var ids []string
	for m, err := range c.Messages.All(context.Background(), ListParams{Limit: 2, Filters: map[string]string{"status": "delivered"}}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.ID)
	}
	if strings.Join(ids, ",") != "msg_1,msg_2,msg_3" {
		t.Fatal(ids)
	}
	if f.seen[0].URL != "/v1/messages?limit=2&status=delivered" || f.seen[1].URL != "/v1/messages?cursor=c2&limit=2&status=delivered" {
		t.Fatal(f.seen[0].URL, f.seen[1].URL)
	}
}

func TestPaginationErrorAndBreak(t *testing.T) {
	_, c := newFake(t, answer{body: `{"data":[{"id":"a"},{"id":"b"}],"has_more":true,"next_cursor":"n"}`}, answer{status: 400, body: `{"error":{"type":"invalid_request","code":"invalid_cursor","message":"x"}}`})
	n := 0
	var last error
	for _, err := range c.Suppressions.All(context.Background(), ListParams{}) {
		if err != nil {
			last = err
			break
		}
		n++
	}
	if n != 2 || !IsCode(last, "invalid_cursor") {
		t.Fatal(n, last)
	}
	f2, c2 := newFake(t, answer{body: `{"data":[{"id":"a"},{"id":"b"}],"has_more":true,"next_cursor":"n"}`})
	for range c2.Domains.All(context.Background(), ListParams{}) {
		break
	}
	if len(f2.seen) != 1 {
		t.Fatal("break should stop fetching")
	}
}

func TestPaths(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		call         func(c *Client) error
		method, path string
	}{
		{func(c *Client) error { _, err := c.Domains.Verify(ctx, "dom_1"); return err }, "POST", "/v1/domains/dom_1/verify"},
		{func(c *Client) error {
			_, err := c.Templates.Render(ctx, "order-receipt", map[string]any{"total": "₦25,000"}, 0)
			return err
		}, "POST", "/v1/templates/order-receipt/render"},
		{func(c *Client) error {
			_, err := c.Templates.CreateVersion(ctx, "tpl_1", &TemplateParams{Subject: "s", HTML: "<p>h</p>"})
			return err
		}, "POST", "/v1/templates/tpl_1/versions"},
		{func(c *Client) error { return c.Contacts.Upsert(ctx, "aud_1", []ContactInput{{Email: "a@b.example"}}) }, "POST", "/v1/audiences/aud_1/contacts"},
		{func(c *Client) error { _, err := c.Contacts.Delete(ctx, "aud_1", "a+b@c.example"); return err }, "DELETE", "/v1/audiences/aud_1/contacts/a+b@c.example"},
		{func(c *Client) error {
			_, err := c.Broadcasts.Send(ctx, "bc_1", "2026-12-20T09:00:00.000Z")
			return err
		}, "POST", "/v1/broadcasts/bc_1/send"},
		{func(c *Client) error { _, err := c.Suppressions.Delete(ctx, "old/x@example.test"); return err }, "DELETE", "/v1/suppressions/old%2Fx@example.test"},
		{func(c *Client) error { _, err := c.Webhooks.RetryDelivery(ctx, "wh_1", "whd_2"); return err }, "POST", "/v1/webhooks/wh_1/deliveries/whd_2/retry"},
		{func(c *Client) error { _, err := c.Webhooks.RotateSecret(ctx, "wh_1"); return err }, "POST", "/v1/webhooks/wh_1/rotate-secret"},
		{func(c *Client) error {
			_, err := c.Inbound.Routes.Create(ctx, &InboundRouteParams{Recipient: "support@in.kolade.example", Actions: []map[string]any{{"type": "webhook"}}})
			return err
		}, "POST", "/v1/inbound/routes"},
		{func(c *Client) error {
			_, err := c.Stats.Get(ctx, StatsParams{Interval: "day", GroupBy: "tag"})
			return err
		}, "GET", "/v1/stats?group_by=tag&interval=day"},
	}
	for _, tt := range tests {
		f, c := newFake(t, answer{body: `{}`})
		if err := tt.call(c); err != nil {
			t.Fatal(tt.path, err)
		}
		if f.seen[0].Method != tt.method || f.seen[0].URL != tt.path {
			t.Fatalf("want %s %s, got %s %s", tt.method, tt.path, f.seen[0].Method, f.seen[0].URL)
		}
	}
}

func TestRaw(t *testing.T) {
	_, c := newFake(t, answer{body: "From: a@b.example\r\n\r\nhi"})
	b, err := c.Inbound.Messages.Raw(context.Background(), "inm_1")
	if err != nil || !strings.HasPrefix(string(b), "From: a@b.example") {
		t.Fatalf("%q %v", b, err)
	}
}

func TestNewNeedsKey(t *testing.T) {
	t.Setenv("NEXBIT_SEND_API_KEY", "")
	if _, err := New(Config{}); err == nil {
		t.Fatal("want error")
	}
	t.Setenv("NEXBIT_SEND_API_KEY", "nbk_test_env")
	t.Setenv("NEXBIT_SEND_API_URL", "")
	c, err := New(Config{})
	if err != nil || c.apiKey != "nbk_test_env" || c.baseURL != DefaultBaseURL || c.maxRetries != 2 {
		t.Fatal(err)
	}
	c, _ = New(Config{APIKey: "k", NoRetries: true})
	if c.maxRetries != 0 {
		t.Fatal("NoRetries")
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Unix(10, 0)
	tests := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"5", 5 * time.Second, true},
		{"", 0, false},
		{"soon", 0, false},
		{time.Unix(13, 0).UTC().Format(http.TimeFormat), 3 * time.Second, true},
		{time.Unix(1, 0).UTC().Format(http.TimeFormat), 0, true},
	}
	for _, tt := range tests {
		got, ok := parseRetryAfter(tt.in, now)
		if got != tt.want || ok != tt.ok {
			t.Errorf("%q: %v %v", tt.in, got, ok)
		}
	}
}
