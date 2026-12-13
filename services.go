package nexbitsend

import (
	"context"
	"iter"
	"net/url"
	"strconv"
)

func esc(s string) string { return url.PathEscape(s) }

func (p ListParams) values() url.Values {
	v := url.Values{}
	for k, x := range p.Filters {
		if x != "" {
			v.Set(k, x)
		}
	}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		v.Set("cursor", p.Cursor)
	}
	return v
}

func list[T any](ctx context.Context, c *Client, path string, p ListParams, opts []RequestOption) (*Page[T], error) {
	var out Page[T]
	err := c.do(ctx, call{method: "GET", path: path, query: p.values(), opts: opts}, &out)
	return &out, err
}

// all walks every page. Stop early by breaking out of the loop; an error ends the walk as the last pair.
func all[T any](ctx context.Context, c *Client, path string, p ListParams, opts []RequestOption) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for {
			page, err := list[T](ctx, c, path, p, opts)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasMore || page.NextCursor == "" {
				return
			}
			p.Cursor = page.NextCursor
		}
	}
}

// MessagesService sends and reads messages.
type MessagesService struct{ c *Client }

// Send sends one message. An Idempotency-Key is added unless you give one, so retries never send twice.
func (s *MessagesService) Send(ctx context.Context, p *SendParams, opts ...RequestOption) (*MessageResult, error) {
	var out MessageResult
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/messages", body: p, idempotent: true, opts: opts}, &out)
}

// Batch sends up to 500 messages, all or nothing; each has its own TemplateData.
func (s *MessagesService) Batch(ctx context.Context, msgs []SendParams, opts ...RequestOption) ([]MessageResult, error) {
	var out struct {
		Data []MessageResult `json:"data"`
	}
	err := s.c.do(ctx, call{method: "POST", path: "/v1/messages/batch", body: map[string]any{"messages": msgs}, idempotent: true, opts: opts}, &out)
	return out.Data, err
}

func (s *MessagesService) Get(ctx context.Context, id string, opts ...RequestOption) (*Message, error) {
	var out Message
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/messages/" + esc(id), opts: opts}, &out)
}

// List returns one page; Filters take status, to, from, tag, since and until.
func (s *MessagesService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Message], error) {
	return list[Message](ctx, s.c, "/v1/messages", p, opts)
}

// All walks every page.
func (s *MessagesService) All(ctx context.Context, p ListParams, opts ...RequestOption) iter.Seq2[Message, error] {
	return all[Message](ctx, s.c, "/v1/messages", p, opts)
}

func (s *MessagesService) Events(ctx context.Context, id string, p ListParams, opts ...RequestOption) (*Page[Event], error) {
	return list[Event](ctx, s.c, "/v1/messages/"+esc(id)+"/events", p, opts)
}

func (s *MessagesService) Content(ctx context.Context, id string, opts ...RequestOption) (*MessageContent, error) {
	var out MessageContent
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/messages/" + esc(id) + "/content", opts: opts}, &out)
}

// Cancel cancels a scheduled message.
func (s *MessagesService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*Message, error) {
	var out Message
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/messages/" + esc(id) + "/cancel", opts: opts}, &out)
}

// DomainsService manages sending domains.
type DomainsService struct{ c *Client }

func (s *DomainsService) Create(ctx context.Context, name string, settings *DomainSettings, opts ...RequestOption) (*Domain, error) {
	body := map[string]any{"name": name}
	if settings != nil {
		if settings.ReturnPathSubdomain != "" {
			body["return_path_subdomain"] = settings.ReturnPathSubdomain
		}
		if settings.TrackingSubdomain != "" {
			body["tracking_subdomain"] = settings.TrackingSubdomain
		}
		if settings.InboundSubdomain != "" {
			body["inbound_subdomain"] = settings.InboundSubdomain
		}
		if settings.TrackOpens != nil {
			body["track_opens"] = *settings.TrackOpens
		}
		if settings.TrackClicks != nil {
			body["track_clicks"] = *settings.TrackClicks
		}
	}
	var out Domain
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/domains", body: body, idempotent: true, opts: opts}, &out)
}
func (s *DomainsService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Domain], error) {
	return list[Domain](ctx, s.c, "/v1/domains", p, opts)
}
func (s *DomainsService) All(ctx context.Context, p ListParams, opts ...RequestOption) iter.Seq2[Domain, error] {
	return all[Domain](ctx, s.c, "/v1/domains", p, opts)
}
func (s *DomainsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Domain, error) {
	var out Domain
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/domains/" + esc(id), opts: opts}, &out)
}
func (s *DomainsService) Update(ctx context.Context, id string, p *DomainSettings, opts ...RequestOption) (*Domain, error) {
	var out Domain
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/domains/" + esc(id), body: p, opts: opts}, &out)
}
func (s *DomainsService) Delete(ctx context.Context, id string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/domains/" + esc(id), opts: opts}, &out)
}

// Verify checks the domain's DNS records now.
func (s *DomainsService) Verify(ctx context.Context, id string, opts ...RequestOption) (*Domain, error) {
	var out Domain
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/domains/" + esc(id) + "/verify", opts: opts}, &out)
}

// TemplatesService manages templates. Ids may be tpl_... or the alias.
type TemplatesService struct{ c *Client }

func (s *TemplatesService) Create(ctx context.Context, p *TemplateParams, opts ...RequestOption) (*Template, error) {
	var out Template
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/templates", body: p, idempotent: true, opts: opts}, &out)
}
func (s *TemplatesService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Template], error) {
	return list[Template](ctx, s.c, "/v1/templates", p, opts)
}
func (s *TemplatesService) All(ctx context.Context, p ListParams, opts ...RequestOption) iter.Seq2[Template, error] {
	return all[Template](ctx, s.c, "/v1/templates", p, opts)
}
func (s *TemplatesService) Get(ctx context.Context, idOrAlias string, opts ...RequestOption) (*Template, error) {
	var out Template
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/templates/" + esc(idOrAlias), opts: opts}, &out)
}

// Update changes name, description or active_version.
func (s *TemplatesService) Update(ctx context.Context, idOrAlias string, fields map[string]any, opts ...RequestOption) (*Template, error) {
	var out Template
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/templates/" + esc(idOrAlias), body: fields, opts: opts}, &out)
}
func (s *TemplatesService) Delete(ctx context.Context, idOrAlias string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/templates/" + esc(idOrAlias), opts: opts}, &out)
}
func (s *TemplatesService) CreateVersion(ctx context.Context, idOrAlias string, p *TemplateParams, opts ...RequestOption) (*TemplateVersion, error) {
	var out TemplateVersion
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/templates/" + esc(idOrAlias) + "/versions", body: p, idempotent: true, opts: opts}, &out)
}

// Render fills the template with data without sending anything. Version 0 renders the active version.
func (s *TemplatesService) Render(ctx context.Context, idOrAlias string, data map[string]any, version int, opts ...RequestOption) (*Rendered, error) {
	body := map[string]any{"data": data}
	if version > 0 {
		body["version"] = version
	}
	var out Rendered
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/templates/" + esc(idOrAlias) + "/render", body: body, opts: opts}, &out)
}

// AudiencesService manages audiences.
type AudiencesService struct{ c *Client }

func (s *AudiencesService) Create(ctx context.Context, name, description string, opts ...RequestOption) (*Audience, error) {
	body := map[string]any{"name": name}
	if description != "" {
		body["description"] = description
	}
	var out Audience
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/audiences", body: body, idempotent: true, opts: opts}, &out)
}
func (s *AudiencesService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Audience], error) {
	return list[Audience](ctx, s.c, "/v1/audiences", p, opts)
}
func (s *AudiencesService) Get(ctx context.Context, id string, opts ...RequestOption) (*Audience, error) {
	var out Audience
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/audiences/" + esc(id), opts: opts}, &out)
}
func (s *AudiencesService) Delete(ctx context.Context, id string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/audiences/" + esc(id), opts: opts}, &out)
}

// ContactsService manages the contacts of an audience.
type ContactsService struct{ c *Client }

// Upsert adds or updates up to 1000 contacts by email.
func (s *ContactsService) Upsert(ctx context.Context, audienceID string, contacts []ContactInput, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: "POST", path: "/v1/audiences/" + esc(audienceID) + "/contacts", body: map[string]any{"contacts": contacts}, idempotent: true, opts: opts}, nil)
}
func (s *ContactsService) List(ctx context.Context, audienceID string, p ListParams, opts ...RequestOption) (*Page[Contact], error) {
	return list[Contact](ctx, s.c, "/v1/audiences/"+esc(audienceID)+"/contacts", p, opts)
}
func (s *ContactsService) All(ctx context.Context, audienceID string, p ListParams, opts ...RequestOption) iter.Seq2[Contact, error] {
	return all[Contact](ctx, s.c, "/v1/audiences/"+esc(audienceID)+"/contacts", p, opts)
}
func (s *ContactsService) Update(ctx context.Context, audienceID, contact string, fields map[string]any, opts ...RequestOption) (*Contact, error) {
	var out Contact
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/audiences/" + esc(audienceID) + "/contacts/" + esc(contact), body: fields, opts: opts}, &out)
}
func (s *ContactsService) Delete(ctx context.Context, audienceID, contact string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/audiences/" + esc(audienceID) + "/contacts/" + esc(contact), opts: opts}, &out)
}

// BroadcastsService manages broadcasts.
type BroadcastsService struct{ c *Client }

func (s *BroadcastsService) Create(ctx context.Context, p *BroadcastParams, opts ...RequestOption) (*Broadcast, error) {
	var out Broadcast
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/broadcasts", body: p, idempotent: true, opts: opts}, &out)
}
func (s *BroadcastsService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Broadcast], error) {
	return list[Broadcast](ctx, s.c, "/v1/broadcasts", p, opts)
}
func (s *BroadcastsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Broadcast, error) {
	var out Broadcast
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/broadcasts/" + esc(id), opts: opts}, &out)
}
func (s *BroadcastsService) Update(ctx context.Context, id string, p *BroadcastParams, opts ...RequestOption) (*Broadcast, error) {
	var out Broadcast
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/broadcasts/" + esc(id), body: p, opts: opts}, &out)
}
func (s *BroadcastsService) Delete(ctx context.Context, id string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/broadcasts/" + esc(id), opts: opts}, &out)
}

// Send sends now, or at scheduledAt (RFC 3339) when it is not empty.
func (s *BroadcastsService) Send(ctx context.Context, id, scheduledAt string, opts ...RequestOption) (*Broadcast, error) {
	body := map[string]any{}
	if scheduledAt != "" {
		body["scheduled_at"] = scheduledAt
	}
	var out Broadcast
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/broadcasts/" + esc(id) + "/send", body: body, idempotent: true, opts: opts}, &out)
}
func (s *BroadcastsService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*Broadcast, error) {
	var out Broadcast
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/broadcasts/" + esc(id) + "/cancel", opts: opts}, &out)
}

// SuppressionsService manages the suppression list.
type SuppressionsService struct{ c *Client }

func (s *SuppressionsService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[Suppression], error) {
	return list[Suppression](ctx, s.c, "/v1/suppressions", p, opts)
}
func (s *SuppressionsService) All(ctx context.Context, p ListParams, opts ...RequestOption) iter.Seq2[Suppression, error] {
	return all[Suppression](ctx, s.c, "/v1/suppressions", p, opts)
}

// Create adds addresses. The answer's shape depends on one or many addresses, so it is returned undecoded.
func (s *SuppressionsService) Create(ctx context.Context, p *SuppressionParams, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: "POST", path: "/v1/suppressions", body: p, idempotent: true, opts: opts}, nil)
}

// Delete removes an address. Complaints can't be removed, and a hard bounce only once per address in 30 days.
func (s *SuppressionsService) Delete(ctx context.Context, address string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/suppressions/" + esc(address), opts: opts}, &out)
}

// WebhooksService manages webhook endpoints and their deliveries.
type WebhooksService struct{ c *Client }

func (s *WebhooksService) Create(ctx context.Context, p *WebhookParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	var out WebhookEndpoint
	q := *p
	q.Enabled = nil
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/webhooks", body: &q, idempotent: true, opts: opts}, &out)
}
func (s *WebhooksService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[WebhookEndpoint], error) {
	return list[WebhookEndpoint](ctx, s.c, "/v1/webhooks", p, opts)
}
func (s *WebhooksService) Get(ctx context.Context, id string, opts ...RequestOption) (*WebhookEndpoint, error) {
	var out WebhookEndpoint
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/webhooks/" + esc(id), opts: opts}, &out)
}
func (s *WebhooksService) Update(ctx context.Context, id string, p *WebhookParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	var out WebhookEndpoint
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/webhooks/" + esc(id), body: p, opts: opts}, &out)
}
func (s *WebhooksService) Delete(ctx context.Context, id string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/webhooks/" + esc(id), opts: opts}, &out)
}

// Test sends a test event of eventType ("" for the default).
func (s *WebhooksService) Test(ctx context.Context, id, eventType string, opts ...RequestOption) (*WebhookDelivery, error) {
	body := map[string]any{}
	if eventType != "" {
		body["type"] = eventType
	}
	var out WebhookDelivery
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/webhooks/" + esc(id) + "/test", body: body, opts: opts}, &out)
}

// RotateSecret makes a new secret; the old one keeps working for 24 hours.
func (s *WebhooksService) RotateSecret(ctx context.Context, id string, opts ...RequestOption) (*WebhookEndpoint, error) {
	var out WebhookEndpoint
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/webhooks/" + esc(id) + "/rotate-secret", opts: opts}, &out)
}
func (s *WebhooksService) Deliveries(ctx context.Context, id string, p ListParams, opts ...RequestOption) (*Page[WebhookDelivery], error) {
	return list[WebhookDelivery](ctx, s.c, "/v1/webhooks/"+esc(id)+"/deliveries", p, opts)
}
func (s *WebhooksService) RetryDelivery(ctx context.Context, id, delivery string, opts ...RequestOption) (*WebhookDelivery, error) {
	var out WebhookDelivery
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/webhooks/" + esc(id) + "/deliveries/" + esc(delivery) + "/retry", opts: opts}, &out)
}

// InboundService groups inbound routes and messages.
type InboundService struct {
	Routes   *InboundRoutesService
	Messages *InboundMessagesService
}

// InboundRoutesService manages inbound routes.
type InboundRoutesService struct{ c *Client }

func (s *InboundRoutesService) Create(ctx context.Context, p *InboundRouteParams, opts ...RequestOption) (*InboundRoute, error) {
	var out InboundRoute
	return &out, s.c.do(ctx, call{method: "POST", path: "/v1/inbound/routes", body: p, idempotent: true, opts: opts}, &out)
}
func (s *InboundRoutesService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[InboundRoute], error) {
	return list[InboundRoute](ctx, s.c, "/v1/inbound/routes", p, opts)
}
func (s *InboundRoutesService) Get(ctx context.Context, id string, opts ...RequestOption) (*InboundRoute, error) {
	var out InboundRoute
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/inbound/routes/" + esc(id), opts: opts}, &out)
}
func (s *InboundRoutesService) Update(ctx context.Context, id string, p *InboundRouteParams, opts ...RequestOption) (*InboundRoute, error) {
	var out InboundRoute
	return &out, s.c.do(ctx, call{method: "PATCH", path: "/v1/inbound/routes/" + esc(id), body: p, opts: opts}, &out)
}
func (s *InboundRoutesService) Delete(ctx context.Context, id string, opts ...RequestOption) (*Deleted, error) {
	var out Deleted
	return &out, s.c.do(ctx, call{method: "DELETE", path: "/v1/inbound/routes/" + esc(id), opts: opts}, &out)
}

// InboundMessagesService reads received mail.
type InboundMessagesService struct{ c *Client }

func (s *InboundMessagesService) List(ctx context.Context, p ListParams, opts ...RequestOption) (*Page[InboundMessage], error) {
	return list[InboundMessage](ctx, s.c, "/v1/inbound/messages", p, opts)
}
func (s *InboundMessagesService) Get(ctx context.Context, id string, opts ...RequestOption) (*InboundMessage, error) {
	var out InboundMessage
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/inbound/messages/" + esc(id), opts: opts}, &out)
}

// Raw returns the original message (RFC 5322).
func (s *InboundMessagesService) Raw(ctx context.Context, id string, opts ...RequestOption) ([]byte, error) {
	var out []byte
	err := s.c.do(ctx, call{method: "GET", path: "/v1/inbound/messages/" + esc(id) + "/raw", raw: true, opts: opts}, &out)
	return out, err
}

// StatsService reads sending statistics.
type StatsService struct{ c *Client }

func (s *StatsService) Get(ctx context.Context, p StatsParams, opts ...RequestOption) (*Stats, error) {
	q := url.Values{}
	for k, v := range map[string]string{"from": p.From, "to": p.To, "interval": p.Interval, "group_by": p.GroupBy} {
		if v != "" {
			q.Set(k, v)
		}
	}
	var out Stats
	return &out, s.c.do(ctx, call{method: "GET", path: "/v1/stats", query: q, opts: opts}, &out)
}
