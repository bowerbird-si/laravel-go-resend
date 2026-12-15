# Security

Review the trust boundaries, credential redaction guarantees, input validation rules, and application responsibilities for `laravel-go-resend`.

## Credential redaction

API keys and webhook signing secrets are kept out of logs, formatting, and error strings:

- `resend.APIKey`, `resend.Client`, `resend.WebhookVerifier`, `laravelresend.Config`, and `laravelresend.VerifyWebhookSignature` implement `String`, `GoString`, `Format`, and `slog.LogValuer` on value receivers so both values and pointers print `[REDACTED]`.
- `resend.APIKey` also implements `MarshalText` and `MarshalJSON` returning `[REDACTED]`.
- Response decoding for `APIKey` and `Webhook` moves newly issued `token` and `signing_secret` values into private fields accessible only via `Token()` and `SigningSecret()`, replacing the entries in `Raw` with `[REDACTED]`.
- Transport, API, and unserializable response errors scrub any occurrence of the configured API key before returning.

## Redirect blocking and base URL checks

The HTTP transport refuses redirects by default (`resend.ErrRedirectNotAllowed`), even when a caller supplies a custom `*http.Client` via `resend.WithHTTPClient`. This prevents forwarding `Authorization: Bearer` headers to third-party origins or downgrading HTTPS requests to HTTP.

`resend.WithBaseURL` rejects embedded credentials (`userinfo`), query strings, fragments, control characters, and schemes other than `http` and `https`.

## Email header injection and attachment limits

Before serializing outbound email or batch requests, the core client enforces:

- **Header injection protection:** CR (`\r`), LF (`\n`), and NUL (`\x00`) bytes are rejected with `resend.ErrHeaderInjection` across `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `ScheduledAt`, `TopicID`, custom `Headers`, `Tags`, `IdempotencyKey`, and `BatchValidation`. Custom header names must be valid RFC 7230 tokens.
- **Attachment validation:** filenames must be non-empty and free of CR/LF/NUL, `/`, `\`, and `..`. `ContentType` is validated with `mime.ParseMediaType`. `ContentID` forbids control characters, whitespace, `<`, and `>`. Remote `Path` values must be `https://` URLs with no embedded userinfo.
- **Size caps:** the core client caps decoded attachment content, attachment JSON, and complete multipart bodies at `resend.DefaultMaxAttachmentBytes` (40 MiB, configurable) and response bodies at `resend.DefaultMaxResponseBytes` (10 MiB, configurable). The Laravel transport enforces `mail.AttachmentLimit` (25 MiB) across all attachments on one email.
- **Path traversal protection:** resource IDs reject empty values, `/`, `\`, `?`, `#`, `%`, `..`, and control characters (`resend.ErrInvalidArgument`).

## Webhook authentication and DoS limits

- **Fail closed by default:** `POST /resend/webhook` rejects requests with `403 Forbidden` when `RESEND_WEBHOOK_SECRET` is empty unless `Config.AllowUnverifiedWebhooks` is explicitly enabled.
- **Constant-time verification:** HMAC-SHA256 signatures are compared with `subtle.ConstantTimeCompare` across all `v1` entries (capped at `resend.MaxWebhookSignatures = 64`).
- **Replay and smuggling protection:** timestamps must be strict base-10 integers within the configured tolerance window; duplicate `svix-id`, `svix-timestamp`, or `svix-signature` headers are rejected; HTTP trailers are rejected with `400 Bad Request`; bodies exceeding `MaxWebhookBodyBytes` (default 1 MiB) return `413 Payload Too Large`.

## Application responsibilities

Applications using this package remain responsible for:

1. Storing `RESEND_API_KEY` and `RESEND_WEBHOOK_SECRET` in a secret manager and rotating keys if exposed.
2. Deduplicating webhook side effects using `event.Headers.SvixID`.
3. Applying rate limiting on the public webhook endpoint at the edge or route middleware layer.
4. Keeping `AllowUnverifiedWebhooks` set to `false` outside local development and tests.

For vulnerability reporting and supported release lines, see [the security policy](../SECURITY.md). For the full internal analysis, see [the threat model](../design/threat-model.md).
