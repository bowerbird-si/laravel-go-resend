# Webhooks

Verify incoming Svix-signed Resend webhook deliveries with constant-time HMAC-SHA256 checks and dispatch all 37 typed events in Laravel for Go.

## How signature verification works

Resend signs every webhook delivery using the Svix headers `svix-id`, `svix-timestamp`, and `svix-signature` over the exact string `"{svix-id}.{svix-timestamp}.{raw_body}"`.

Use `resend.NewWebhookVerifier` in framework-free Go code:

```go
verifier, err := resend.NewWebhookVerifier(secret,
	resend.WithWebhookTolerance(5*time.Minute),
)
if err != nil {
	return err
}

if err := verifier.Verify(rawBody, req.Header); err != nil {
	// Reject with HTTP 403.
	return err
}
```

Key behaviors enforced by `WebhookVerifier`:

- Strips an optional `whsec_` prefix and strictly base64-decodes the signing key, rejecting empty or malformed secrets with `resend.ErrInvalidWebhookSecret`.
- Requires `svix-id`, `svix-timestamp`, and `svix-signature` to be present and non-empty (`resend.ErrMissingWebhookHeaders`). `Verify(payload, http.Header)` also rejects duplicate values for any of those headers (`resend.ErrDuplicateWebhookHeaders`).
- Parses `svix-timestamp` as a strict base-10 integer (`resend.ErrInvalidWebhookTimestamp`) and checks the inclusive tolerance window with overflow-safe arithmetic (`resend.ErrWebhookTimestampTooOld`, `resend.ErrWebhookTimestampTooNew`).
- Evaluates up to `resend.MaxWebhookSignatures` (64) space-separated tokens, ignores non-`v1` versions, and compares all `v1` signatures in constant time without early exit (`resend.ErrWebhookSignatureMismatch`).

## Built-in Laravel route and middleware

When `Config.Routes` is `true` (the default), `laravelresend.Package` mounts `POST /<Path>/webhook` (default `/resend/webhook`, route name `resend.webhook`) on `app.Bare(...)` so session and CSRF middleware do not block external webhook deliveries.

- When `Config.WebhookSecret` is set, the route attaches `laravelresend.NewVerifyWebhookSignature(verifier)`. Failed verification returns `403 Forbidden`. Bodies larger than `MaxWebhookBodyBytes` (default 1 MiB) return `413 Payload Too Large`.
- When `Config.WebhookSecret` is empty, the endpoint **fails closed with `403 Forbidden`** unless `Config.AllowUnverifiedWebhooks` is explicitly set to `true` for local testing.
- Invalid JSON or a payload missing a string `"type"` field returns `400 Bad Request` with `"Invalid payload"`.
- A recognized event dispatches the corresponding typed struct via `go.laravel.com/event` and returns `200 OK` with `"Webhook handled"`.
- An unrecognized event type returns `200 OK` with an empty body and dispatches nothing.

You can also mount `laravelresend.NewVerifyWebhookSignature(verifier)` on a custom route and read authenticated headers inside your handler with `laravelresend.VerifiedHeaders(r)`.

## Deduplicating deliveries

Every dispatched event carries `Headers` (`SvixID`, `SvixTimestamp`, `SvixSignature`, plus `Headers.Map()`). Use `event.Headers.SvixID` as an idempotency key in your listeners so retried deliveries do not run side effects twice.

## Supported webhook events

`laravelresend` dispatches all 37 event types from `resend/resend-laravel` v1.7.0. Every event embeds `WebhookPayload` (`Payload map[string]any`, `RawPayload json.RawMessage`, `Headers WebhookHeaders`) and implements `WebhookEvent` (`EventType() string`).

| Group | Event types |
| --- | --- |
| Contacts | `ContactCreated`, `ContactDeleted`, `ContactTopicsUpdated`, `ContactUpdated` |
| Domains | `DomainCreated`, `DomainDeleted`, `DomainUpdated` |
| Emails | `EmailBounced`, `EmailClicked`, `EmailComplained`, `EmailDelivered`, `EmailDeliveryDelayed`, `EmailFailed`, `EmailOpened`, `EmailReceived`, `EmailScheduled`, `EmailSent`, `EmailSuppressed` |
| Inboxes | `InboxCreated`, `InboxDeleted`, `InboxDraftCreated`, `InboxDraftDeleted`, `InboxDraftSent`, `InboxDraftUpdated`, `InboxEmailReceived`, `InboxEmailSent`, `InboxThreadAssigned`, `InboxThreadCreated`, `InboxThreadFolderUpdated`, `InboxThreadLabelsUpdated`, `InboxThreadUnassigned`, `InboxUpdated` |
| Suppressions | `SuppressionAdded`, `SuppressionRemoved` |
| Topics | `TopicCreated`, `TopicDeleted`, `TopicUpdated` |
