package nexbitsend

import "encoding/json"

// Attachment is a file sent with a message. Content is base64.
type Attachment struct {
	Filename    string  `json:"filename"`
	Content     string  `json:"content"`
	ContentType string  `json:"content_type,omitempty"`
	ContentID   *string `json:"content_id,omitempty"`
}

// SendParams is the body of POST /v1/messages (and each message of a batch).
type SendParams struct {
	From               string                    `json:"from"`
	To                 []string                  `json:"to"`
	Cc                 []string                  `json:"cc,omitempty"`
	Bcc                []string                  `json:"bcc,omitempty"`
	ReplyTo            []string                  `json:"reply_to,omitempty"`
	Subject            string                    `json:"subject,omitempty"`
	HTML               string                    `json:"html,omitempty"`
	Text               string                    `json:"text,omitempty"`
	TemplateID         string                    `json:"template_id,omitempty"`
	TemplateVersion    int                       `json:"template_version,omitempty"`
	TemplateData       map[string]any            `json:"template_data,omitempty"`
	RecipientVariables map[string]map[string]any `json:"recipient_variables,omitempty"`
	Headers            map[string]string         `json:"headers,omitempty"`
	Attachments        []Attachment              `json:"attachments,omitempty"`
	Tags               map[string]string         `json:"tags,omitempty"`
	Metadata           map[string]string         `json:"metadata,omitempty"`
	Stream             string                    `json:"stream,omitempty"`
	IPPool             string                    `json:"ip_pool,omitempty"`
	TrackOpens         *bool                     `json:"track_opens,omitempty"`
	TrackClicks        *bool                     `json:"track_clicks,omitempty"`
	Unsubscribe        *bool                     `json:"unsubscribe,omitempty"`
	// ScheduledAt is an RFC 3339 time at most 30 days ahead.
	ScheduledAt string `json:"scheduled_at,omitempty"`
	TestMode    bool   `json:"test_mode,omitempty"`
}

// Bool returns a pointer, for the optional switches of SendParams.
func Bool(b bool) *bool { return &b }

// MessageResult is the answer to a send.
type MessageResult struct {
	ID          string `json:"id"`
	Object      string `json:"object"`
	Status      string `json:"status"`
	Mode        string `json:"mode,omitempty"`
	ScheduledAt string `json:"scheduled_at,omitempty"`
	Recipients  []struct {
		ID      string `json:"id"`
		Address string `json:"address"`
		Status  string `json:"status"`
	} `json:"recipients"`
}

// Recipient of a message, with its delivery state.
type Recipient struct {
	ID           string  `json:"id"`
	Address      string  `json:"address"`
	Kind         string  `json:"kind,omitempty"`
	Status       string  `json:"status"`
	SMTPCode     *int    `json:"smtp_code,omitempty"`
	SMTPResponse *string `json:"smtp_response,omitempty"`
	DeliveredAt  *string `json:"delivered_at,omitempty"`
	OpenedAt     *string `json:"opened_at,omitempty"`
	ClickedAt    *string `json:"clicked_at,omitempty"`
}

// Message as stored.
type Message struct {
	ID          string            `json:"id"`
	Object      string            `json:"object"`
	Status      string            `json:"status"`
	Mode        string            `json:"mode,omitempty"`
	Stream      string            `json:"stream,omitempty"`
	From        string            `json:"from"`
	Subject     string            `json:"subject"`
	To          []string          `json:"to"`
	Tags        map[string]string `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	ScheduledAt *string           `json:"scheduled_at,omitempty"`
	CreatedAt   string            `json:"created_at"`
	Recipients  []Recipient       `json:"recipients,omitempty"`
}

// Event in a message's timeline.
type Event struct {
	ID         string         `json:"id"`
	Object     string         `json:"object"`
	Type       string         `json:"type"`
	MessageID  string         `json:"message_id"`
	Recipient  *string        `json:"recipient,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
	OccurredAt string         `json:"occurred_at,omitempty"`
	CreatedAt  string         `json:"created_at"`
}

// MessageContent is a message's stored body.
type MessageContent struct {
	Subject string  `json:"subject,omitempty"`
	HTML    *string `json:"html,omitempty"`
	Text    *string `json:"text,omitempty"`
}

// Page is one page of a list (CONTRACTS 11.3).
type Page[T any] struct {
	Data       []T    `json:"data"`
	HasMore    bool   `json:"has_more"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// ListParams pages through a list.
type ListParams struct {
	// Limit is 1 to 100 (default 25).
	Limit  int
	Cursor string
	// Filters are extra query parameters (status, to, tag, since, until, ...).
	Filters map[string]string
}

// Deleted is the answer to a delete.
type Deleted struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

// Domain is a sending domain with its DNS records.
type Domain struct {
	ID         string            `json:"id"`
	Object     string            `json:"object"`
	Name       string            `json:"name"`
	Status     string            `json:"status"`
	Records    []json.RawMessage `json:"records,omitempty"`
	VerifiedAt *string           `json:"verified_at,omitempty"`
	CreatedAt  string            `json:"created_at"`
}

// DomainSettings are the changeable settings of a domain.
type DomainSettings struct {
	ReturnPathSubdomain string `json:"return_path_subdomain,omitempty"`
	TrackingSubdomain   string `json:"tracking_subdomain,omitempty"`
	InboundSubdomain    string `json:"inbound_subdomain,omitempty"`
	TrackOpens          *bool  `json:"track_opens,omitempty"`
	TrackClicks         *bool  `json:"track_clicks,omitempty"`
}

// TemplateVersion is one version of a template.
type TemplateVersion struct {
	ID        string          `json:"id"`
	Object    string          `json:"object"`
	Version   int             `json:"version"`
	Subject   string          `json:"subject"`
	HTML      string          `json:"html"`
	Text      string          `json:"text,omitempty"`
	Variables []string        `json:"variables,omitempty"`
	Design    json.RawMessage `json:"design,omitempty"`
	Active    bool            `json:"active,omitempty"`
	CreatedAt string          `json:"created_at"`
}

// Template is a reusable email.
type Template struct {
	ID            string           `json:"id"`
	Object        string           `json:"object"`
	Name          string           `json:"name"`
	Alias         *string          `json:"alias,omitempty"`
	Description   *string          `json:"description,omitempty"`
	ActiveVersion *TemplateVersion `json:"active_version,omitempty"`
	CreatedAt     string           `json:"created_at"`
}

// TemplateParams creates a template or a version of one.
type TemplateParams struct {
	Name        string          `json:"name,omitempty"`
	Alias       string          `json:"alias,omitempty"`
	Description string          `json:"description,omitempty"`
	Subject     string          `json:"subject,omitempty"`
	HTML        string          `json:"html,omitempty"`
	Text        string          `json:"text,omitempty"`
	Design      json.RawMessage `json:"design,omitempty"`
}

// Rendered is a template filled in with data.
type Rendered struct {
	Subject          string   `json:"subject"`
	HTML             string   `json:"html"`
	Text             string   `json:"text,omitempty"`
	MissingVariables []string `json:"missing_variables,omitempty"`
}

// Audience is a list of contacts.
type Audience struct {
	ID           string  `json:"id"`
	Object       string  `json:"object"`
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	Contacts     int     `json:"contacts,omitempty"`
	Subscribed   int     `json:"subscribed,omitempty"`
	Unsubscribed int     `json:"unsubscribed,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// ContactInput adds or updates a contact by email.
type ContactInput struct {
	Email     string         `json:"email"`
	FirstName string         `json:"first_name,omitempty"`
	LastName  string         `json:"last_name,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	Status    string         `json:"status,omitempty"`
}

// Contact in an audience.
type Contact struct {
	ContactInput
	ID         string `json:"id"`
	Object     string `json:"object"`
	AudienceID string `json:"audience_id"`
	CreatedAt  string `json:"created_at"`
}

// BroadcastParams creates or changes a broadcast.
type BroadcastParams struct {
	Name       string            `json:"name,omitempty"`
	AudienceID string            `json:"audience_id,omitempty"`
	From       string            `json:"from,omitempty"`
	ReplyTo    string            `json:"reply_to,omitempty"`
	Subject    string            `json:"subject,omitempty"`
	HTML       string            `json:"html,omitempty"`
	Text       string            `json:"text,omitempty"`
	TemplateID string            `json:"template_id,omitempty"`
	Tags       map[string]string `json:"tags,omitempty"`
}

// Broadcast is one email to an audience.
type Broadcast struct {
	ID          string  `json:"id"`
	Object      string  `json:"object"`
	Name        string  `json:"name"`
	AudienceID  string  `json:"audience_id"`
	Status      string  `json:"status"`
	ScheduledAt *string `json:"scheduled_at,omitempty"`
	Total       int     `json:"total,omitempty"`
	Sent        int     `json:"sent,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

// Suppression is an address Send won't mail.
type Suppression struct {
	ID        string  `json:"id"`
	Object    string  `json:"object"`
	Address   string  `json:"address"`
	Stream    string  `json:"stream,omitempty"`
	Reason    string  `json:"reason"`
	CreatedAt string  `json:"created_at"`
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// SuppressionParams adds addresses to the suppression list.
type SuppressionParams struct {
	Address   string   `json:"address,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
	Stream    string   `json:"stream,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	Details   string   `json:"details,omitempty"`
}

// WebhookEndpoint receives events. Secret is only set in the answers to create and rotate-secret.
type WebhookEndpoint struct {
	ID          string   `json:"id"`
	Object      string   `json:"object"`
	URL         string   `json:"url"`
	Description *string  `json:"description,omitempty"`
	Events      []string `json:"events"`
	Enabled     bool     `json:"enabled"`
	Secret      string   `json:"secret,omitempty"`
	CreatedAt   string   `json:"created_at"`
}

// WebhookParams creates or changes an endpoint.
type WebhookParams struct {
	URL         string   `json:"url,omitempty"`
	Events      []string `json:"events,omitempty"`
	Description string   `json:"description,omitempty"`
	Enabled     *bool    `json:"enabled,omitempty"`
}

// WebhookDelivery is one attempt series for an event.
type WebhookDelivery struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	EventID   string `json:"event_id"`
	EventType string `json:"event_type"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	CreatedAt string `json:"created_at"`
}

// InboundRoute sends mail for an address to actions (webhook, store, forward).
type InboundRoute struct {
	ID          string           `json:"id"`
	Object      string           `json:"object"`
	Description *string          `json:"description"`
	Recipient   string           `json:"recipient"`
	Filters     map[string]any   `json:"filters,omitempty"`
	Actions     []map[string]any `json:"actions"`
	Priority    int              `json:"priority"`
	Enabled     bool             `json:"enabled"`
	CreatedAt   string           `json:"created_at"`
}

// InboundRouteParams creates or changes a route.
type InboundRouteParams struct {
	Recipient   string           `json:"recipient,omitempty"`
	Actions     []map[string]any `json:"actions,omitempty"`
	Description string           `json:"description,omitempty"`
	Filters     map[string]any   `json:"filters,omitempty"`
	Priority    *int             `json:"priority,omitempty"`
	Enabled     *bool            `json:"enabled,omitempty"`
}

// InboundMessage is mail received on a route.
type InboundMessage struct {
	ID         string         `json:"id"`
	Object     string         `json:"object"`
	RouteID    *string        `json:"route_id,omitempty"`
	MailFrom   string         `json:"mail_from,omitempty"`
	RcptTo     []string       `json:"rcpt_to,omitempty"`
	From       string         `json:"from,omitempty"`
	Subject    string         `json:"subject,omitempty"`
	ReceivedAt string         `json:"received_at,omitempty"`
	Parsed     map[string]any `json:"parsed,omitempty"`
}

// StatsParams selects a statistics window. Empty fields take the API's defaults.
type StatsParams struct {
	From     string
	To       string
	Interval string // hour or day
	GroupBy  string // tag, domain, stream or provider
}

// Stats are sending statistics.
type Stats struct {
	Object   string             `json:"object"`
	Interval string             `json:"interval"`
	From     string             `json:"from"`
	To       string             `json:"to"`
	Totals   map[string]float64 `json:"totals"`
	Rates    map[string]float64 `json:"rates,omitempty"`
	Data     []struct {
		Time    string             `json:"time"`
		Metrics map[string]float64 `json:"metrics"`
	} `json:"data"`
	Groups json.RawMessage `json:"groups,omitempty"`
}
