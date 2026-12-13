# nexbitsend (Go)

The official Go client for [Nexbit Send](https://send.getnexbit.com): send email, manage domains, templates,
audiences, broadcasts, suppressions, webhooks and inbound mail, and verify webhook signatures. Standard library only,
Go 1.27 or later, MIT licence, version 0.1.0.

```sh
go get getnexbit.com/go/nexbitsend@v0.1.0
```

Until the module is published (an owner step, `docs/runbooks/sdk-release.md`) use a `replace` directive pointing at a
checkout of `sdks/go/nexbitsend`.

## Quick start

```go
c, err := nexbitsend.New(nexbitsend.Config{APIKey: os.Getenv("NEXBIT_SEND_API_KEY")})
if err != nil { log.Fatal(err) }
res, err := c.Messages.Send(ctx, &nexbitsend.SendParams{From: "Kolade Market <orders@kolade.example>", To: []string{"ada@example.com"}, Subject: "Your order is on its way", HTML: "<p>It ships today.</p>"})
if err != nil { log.Fatal(err) }
fmt.Println(res.ID)
```

## What it does for you

- **Retries safely**: 429, 5xx and network errors are retried twice with back-off, waiting as long as `Retry-After`
  asks. Every send carries an `Idempotency-Key`, so a retry never sends twice; give your own with
  `nexbitsend.WithIdempotencyKey("order-A-20391")`.
- **Typed errors**: `*nexbitsend.Error` has `Status`, `Type`, `Code`, `Message`, `Param`, `RequestID`, `RetryAfter`;
  check a code with `nexbitsend.IsCode(err, "sending_limit_reached")`. No answer at all is a `*ConnectionError`.
- **Pages**: `List` returns one page; `All` is an iterator over every page:

```go
for m, err := range c.Messages.All(ctx, nexbitsend.ListParams{Filters: map[string]string{"status": "bounced"}}) {
	if err != nil { return err }
	fmt.Println(m.ID, m.To)
}
```

- **Timeouts**: 30 s per attempt (`Config.Timeout`); the context you pass cancels everything.

## Templates and batches

```go
c.Messages.Send(ctx, &nexbitsend.SendParams{From: "orders@kolade.example", To: []string{"ada@example.com"},
	TemplateID: "order-receipt", TemplateData: map[string]any{"first_name": "Ada", "total": "₦25,000"}})

c.Messages.Batch(ctx, []nexbitsend.SendParams{ /* up to 500, each with its own TemplateData */ })
```

## Webhooks

```go
http.Handle("/hooks/nexbit", nexbitsend.WebhookHandler(func(r *http.Request, ev *nexbitsend.WebhookEvent) error {
	// ev.ID is unique: store it and skip events you have already handled.
	log.Println(ev.Type, string(ev.Data))
	return nil
}, os.Getenv("NEXBIT_SEND_WEBHOOK_SECRET")))
```

Or call `nexbitsend.VerifyWebhook(body, header, time.Now(), 0, secret)` yourself. While you rotate a secret pass both.
