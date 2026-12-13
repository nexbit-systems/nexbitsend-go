package nexbitsend

import (
	"context"
	"testing"
)

// Every method reaches the API with the documented method and path.
func TestEveryMethod(t *testing.T) {
	ctx := context.Background()
	lp := ListParams{}
	calls := map[string]func(c *Client) error{
		"GET /v1/messages/msg_1":         func(c *Client) error { _, e := c.Messages.Get(ctx, "msg_1"); return e },
		"GET /v1/messages":               func(c *Client) error { _, e := c.Messages.List(ctx, lp); return e },
		"GET /v1/messages/msg_1/events":  func(c *Client) error { _, e := c.Messages.Events(ctx, "msg_1", lp); return e },
		"GET /v1/messages/msg_1/content": func(c *Client) error { _, e := c.Messages.Content(ctx, "msg_1"); return e },
		"POST /v1/domains": func(c *Client) error {
			_, e := c.Domains.Create(ctx, "kolade.example", &DomainSettings{ReturnPathSubdomain: "bounce", TrackingSubdomain: "t", InboundSubdomain: "in", TrackOpens: Bool(true), TrackClicks: Bool(false)})
			return e
		},
		"GET /v1/domains":           func(c *Client) error { _, e := c.Domains.List(ctx, lp); return e },
		"GET /v1/domains/dom_1":     func(c *Client) error { _, e := c.Domains.Get(ctx, "dom_1"); return e },
		"PATCH /v1/domains/dom_1":   func(c *Client) error { _, e := c.Domains.Update(ctx, "dom_1", &DomainSettings{}); return e },
		"DELETE /v1/domains/dom_1":  func(c *Client) error { _, e := c.Domains.Delete(ctx, "dom_1"); return e },
		"POST /v1/templates":        func(c *Client) error { _, e := c.Templates.Create(ctx, &TemplateParams{Name: "n"}); return e },
		"GET /v1/templates":         func(c *Client) error { _, e := c.Templates.List(ctx, lp); return e },
		"GET /v1/templates/welcome": func(c *Client) error { _, e := c.Templates.Get(ctx, "welcome"); return e },
		"PATCH /v1/templates/welcome": func(c *Client) error {
			_, e := c.Templates.Update(ctx, "welcome", map[string]any{"name": "x"})
			return e
		},
		"DELETE /v1/templates/welcome":     func(c *Client) error { _, e := c.Templates.Delete(ctx, "welcome"); return e },
		"POST /v1/audiences":               func(c *Client) error { _, e := c.Audiences.Create(ctx, "Customers", "All"); return e },
		"GET /v1/audiences":                func(c *Client) error { _, e := c.Audiences.List(ctx, lp); return e },
		"GET /v1/audiences/aud_1":          func(c *Client) error { _, e := c.Audiences.Get(ctx, "aud_1"); return e },
		"DELETE /v1/audiences/aud_1":       func(c *Client) error { _, e := c.Audiences.Delete(ctx, "aud_1"); return e },
		"GET /v1/audiences/aud_1/contacts": func(c *Client) error { _, e := c.Contacts.List(ctx, "aud_1", lp); return e },
		"PATCH /v1/audiences/aud_1/contacts/ctc_1": func(c *Client) error {
			_, e := c.Contacts.Update(ctx, "aud_1", "ctc_1", map[string]any{"first_name": "Ada"})
			return e
		},
		"POST /v1/broadcasts":             func(c *Client) error { _, e := c.Broadcasts.Create(ctx, &BroadcastParams{Name: "n"}); return e },
		"GET /v1/broadcasts":              func(c *Client) error { _, e := c.Broadcasts.List(ctx, lp); return e },
		"GET /v1/broadcasts/bc_1":         func(c *Client) error { _, e := c.Broadcasts.Get(ctx, "bc_1"); return e },
		"PATCH /v1/broadcasts/bc_1":       func(c *Client) error { _, e := c.Broadcasts.Update(ctx, "bc_1", &BroadcastParams{}); return e },
		"DELETE /v1/broadcasts/bc_1":      func(c *Client) error { _, e := c.Broadcasts.Delete(ctx, "bc_1"); return e },
		"POST /v1/broadcasts/bc_1/cancel": func(c *Client) error { _, e := c.Broadcasts.Cancel(ctx, "bc_1"); return e },
		"GET /v1/suppressions":            func(c *Client) error { _, e := c.Suppressions.List(ctx, lp); return e },
		"POST /v1/suppressions":           func(c *Client) error { return c.Suppressions.Create(ctx, &SuppressionParams{Address: "a@b.example"}) },
		"POST /v1/webhooks": func(c *Client) error {
			_, e := c.Webhooks.Create(ctx, &WebhookParams{URL: "https://kolade.example/hooks", Enabled: Bool(true)})
			return e
		},
		"GET /v1/webhooks":      func(c *Client) error { _, e := c.Webhooks.List(ctx, lp); return e },
		"GET /v1/webhooks/wh_1": func(c *Client) error { _, e := c.Webhooks.Get(ctx, "wh_1"); return e },
		"PATCH /v1/webhooks/wh_1": func(c *Client) error {
			_, e := c.Webhooks.Update(ctx, "wh_1", &WebhookParams{Enabled: Bool(false)})
			return e
		},
		"DELETE /v1/webhooks/wh_1":         func(c *Client) error { _, e := c.Webhooks.Delete(ctx, "wh_1"); return e },
		"POST /v1/webhooks/wh_1/test":      func(c *Client) error { _, e := c.Webhooks.Test(ctx, "wh_1", "message.delivered"); return e },
		"GET /v1/webhooks/wh_1/deliveries": func(c *Client) error { _, e := c.Webhooks.Deliveries(ctx, "wh_1", lp); return e },
		"GET /v1/inbound/routes":           func(c *Client) error { _, e := c.Inbound.Routes.List(ctx, lp); return e },
		"GET /v1/inbound/routes/inr_1":     func(c *Client) error { _, e := c.Inbound.Routes.Get(ctx, "inr_1"); return e },
		"PATCH /v1/inbound/routes/inr_1":   func(c *Client) error { _, e := c.Inbound.Routes.Update(ctx, "inr_1", &InboundRouteParams{}); return e },
		"DELETE /v1/inbound/routes/inr_1":  func(c *Client) error { _, e := c.Inbound.Routes.Delete(ctx, "inr_1"); return e },
		"GET /v1/inbound/messages":         func(c *Client) error { _, e := c.Inbound.Messages.List(ctx, lp); return e },
		"GET /v1/inbound/messages/inm_1":   func(c *Client) error { _, e := c.Inbound.Messages.Get(ctx, "inm_1"); return e },
	}
	for want, call := range calls {
		f, c := newFake(t, answer{body: `{}`})
		if err := call(c); err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		got := f.seen[0].Method + " " + f.seen[0].URL
		if got != want {
			t.Errorf("want %s, got %s", want, got)
		}
	}
	// Webhook create never sends "enabled" (the API rejects unknown fields on create).
	f, c := newFake(t, answer{body: `{}`})
	_, _ = c.Webhooks.Create(ctx, &WebhookParams{URL: "https://kolade.example/h", Enabled: Bool(true)})
	if f.seen[0].Body != `{"url":"https://kolade.example/h"}` {
		t.Fatal(f.seen[0].Body)
	}
}
