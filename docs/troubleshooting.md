# Troubleshooting

Diagnose common client, mail transport, and webhook verification errors using the exact Go error sentinels and HTTP status codes returned by `laravel-go-resend`.

## `laravelresend.ErrAPIKeyMissing` when calling `Client(ctx)` or sending mail

- **Symptom:** `laravelresend.Client(ctx)` or `mail.Use("resend").Send(...)` returns `missing Resend API key: set RESEND_API_KEY`.
- **Cause:** Neither `RESEND_API_KEY`, `config.Mail.Resend.Key`, `SERVICES_RESEND_KEY`, nor `cfg.APIKey` was set. Because client creation is lazy, the application boots without failing until mail or API access is attempted.
- **Fix:** Set `RESEND_API_KEY` in `.env` or pass `cfg.APIKey` in a `laravelresend.New` callback.

## `POST /resend/webhook` returns `403 Forbidden`

- **Symptom:** Incoming webhook deliveries fail with HTTP 403 even with a valid JSON payload.
- **Cause:** One of four conditions failed:
  1. `RESEND_WEBHOOK_SECRET` is empty and `AllowUnverifiedWebhooks` is `false` (the safe default).
  2. The `svix-signature` does not match the raw request body (`resend.ErrWebhookSignatureMismatch`). Check whether upstream middleware modified or parsed the body before `VerifyWebhookSignature` ran.
  3. The `svix-timestamp` is outside `WebhookTolerance` (`resend.ErrWebhookTimestampTooOld` or `resend.ErrWebhookTimestampTooNew`). Check server clock skew with NTP.
  4. Multiple values were sent for `svix-id`, `svix-timestamp`, or `svix-signature` (`resend.ErrDuplicateWebhookHeaders`).
- **Fix:** Confirm `RESEND_WEBHOOK_SECRET` matches the endpoint signing secret from Resend, mount the route on `app.Bare(...)` (automatic when using `Package`), and keep body-modifying middleware after signature verification.

## `POST /resend/webhook` returns `413 Payload Too Large` or `400 Bad Request`

- **Symptom:** Webhook deliveries fail before event dispatch with HTTP 413 or 400.
- **Cause:** HTTP 413 means the body exceeded `Config.MaxWebhookBodyBytes` (default 1 MiB). HTTP 400 means the body was not a valid JSON object containing a string `"type"` field, had trailing JSON tokens, or included HTTP trailers.
- **Fix:** Increase `Config.MaxWebhookBodyBytes` if you receive unusually large webhook payloads, and verify the sender transmits valid UTF-8 JSON with a `"type"` key.

## `resend.ErrHeaderInjection` or `resend.ErrInvalidAttachment` on send

- **Symptom:** `client.Emails.Send` or `Transport.Send` fails locally before making an HTTP request.
- **Cause:** An email address, subject, header name/value, tag, or idempotency key contains `\r`, `\n`, or `\x00`; a custom header name is not a valid RFC 7230 token; an attachment filename contains `/`, `\`, or `..`; or a remote attachment `Path` is not an `https://` URL without embedded credentials.
- **Fix:** Strip control characters from user-supplied subject/header values, use bare filenames without directory segments, and serve remote attachments over credential-free HTTPS URLs.

## `resend.ErrRedirectNotAllowed` on API calls

- **Symptom:** API calls fail with `resend.ErrRedirectNotAllowed`.
- **Cause:** The target endpoint responded with an HTTP 3xx redirect. The client refuses redirects so `Authorization: Bearer` headers are never forwarded to another host or downgraded to HTTP.
- **Fix:** Point `RESEND_BASE_URL` or `resend.WithBaseURL` directly at the final API endpoint (default `https://api.resend.com/`).

## Matching API errors programmatically

Use `errors.As` with `*resend.APIError` to inspect the HTTP status, Resend error name, and message:

```go
var apiErr *resend.APIError
if errors.As(err, &apiErr) {
	// apiErr.StatusCode, apiErr.Name (e.g. "rate_limit_exceeded"), apiErr.Message
}
```
