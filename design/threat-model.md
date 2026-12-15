# Threat model: laravel-go-resend

This document covers the trust boundaries, attacker capabilities, and mitigations for `github.com/bowerbird-si/laravel-go-resend` (both the framework-free `resend` core package and the `laravelresend` Laravel for Go adapter).

## Assets

1. **Resend API key (`RESEND_API_KEY`)**: bearer credential granting email send and account management access on the Resend API.
2. **Webhook signing secret (`RESEND_WEBHOOK_SECRET`)**: shared HMAC-SHA256 secret authenticating incoming Svix-signed Resend webhook deliveries.
3. **Outbound email integrity**: sender, recipients, subject, headers, body, and attachments delivered via Resend.
4. **Application webhook event dispatch**: internal Laravel events triggered from verified webhook payloads.
5. **Process availability**: CPU and memory consumption when processing untrusted webhook payloads, API responses, and email attachments.

## Trust boundaries

| Boundary | Untrusted side | Trusted side |
| --- | --- | --- |
| Outbound HTTP client | Untrusted user inputs in email fields, headers, tags, attachments, resource IDs; API responses and redirects | Resend client, API key, application caller |
| Inbound webhook endpoint | HTTP request method, headers (`svix-id`, `svix-timestamp`, `svix-signature`), raw body, JSON payload | Webhook signing secret, application event listeners |
| Configuration and logging | Error messages, structured logs (`slog`), `fmt` formatting (`%v`, `%#v`, `%s`), JSON marshaling | API key and webhook signing secret |

## Threats and mitigations

### 1. API key and webhook secret exposure

- **Threat**: API keys or webhook secrets leak into logs, panic traces, `fmt` formatting (`%v`, `%+v`, `%#v`, `%s`), JSON serialization, error strings, or HTTP redirects to third-party hosts.
- **Mitigations**:
  - `APIKey`, `Client`, `WebhookVerifier`, `laravelresend.Config`, and `laravelresend.VerifyWebhookSignature` keep secret material in unexported fields or redacted types and implement `String()`, `GoString()`, `Format()`, and `slog.LogValuer` (for both values and pointers) so secret bytes are always rendered as `[REDACTED]`.
  - `APIKey` implements `encoding.TextMarshaler` and `json.Marshaler` returning `[REDACTED]` so marshaling never reveals credentials.
  - Transport and API error messages scrub any occurrence of the configured API key before returning.
  - The default HTTP client refuses HTTP redirects (`CheckRedirect` returns `ErrRedirectNotAllowed`) so an `Authorization: Bearer` header is never forwarded to another origin or downgraded to plaintext HTTP.
  - Custom `BaseURL` values reject embedded userinfo, query strings, fragments, control characters, and schemes other than `http` and `https`.

### 2. Header injection and smuggling via email and request fields

- **Threat**: Attacker-controlled values in `from`, `to`, `cc`, `bcc`, `reply_to`, `subject`, custom email `headers`, `tags`, `scheduled_at`, `topic_id`, `idempotency_key`, or `x-batch-validation` contain CR (`\r`), LF (`\n`), or NUL (`\x00`) bytes to inject SMTP/HTTP headers or corrupt downstream MIME construction.
- **Mitigations**:
  - All outbound email header-bearing fields, tag names/values, and HTTP request option headers (`Idempotency-Key`, `x-batch-validation`) are validated before serialization; any CR, LF, or NUL byte returns `ErrHeaderInjection`.
  - Custom email header names must be non-empty RFC 7230 token strings (no whitespace, `:`, CR/LF/NUL, or non-token ASCII).
  - The `laravelresend` mail transport strips bypassed transport headers (`from`, `to`, `cc`, `bcc`, `subject`, `content-type`, `sender`, `reply-to`, `resend-idempotency-key`) case-insensitively and validates all remaining headers and recipients before calling the core client.

### 3. Attachment handling, traversal, SSRF, and memory exhaustion

- **Threat**: Malicious attachment metadata (filenames with path separators, `..`, or CR/LF/NUL; invalid content types or `Content-ID` values), unsafe remote `path` URLs (`file://`, credentials in URL, non-HTTPS schemes), or oversized attachments causing OOM or header injection.
- **Mitigations**:
  - Attachment `Filename` must be non-empty and free of CR, LF, NUL, `/`, `\`, and `..` path traversal.
  - Attachment `ContentType` (when set) is parsed with `mime.ParseMediaType` and rejected if malformed or containing CR/LF/NUL.
  - Attachment `ContentID` (when set) must contain no CR/LF/NUL, whitespace, `<`, or `>`.
  - Attachment `Path` (remote URL) must be an `https://` URL with a non-empty host, no embedded userinfo, and no control characters.
  - Combined attachment payload size is bounded (default `DefaultMaxAttachmentBytes = 40 << 20` in core, configurable via `WithMaxAttachmentBytes`; Laravel `mail.AttachmentLimit = 25 << 20` in the adapter). Base64-encoded content strings are validated against the decoded byte cap as well as total payload size.
  - In `laravelresend`, `text/calendar` attachments pass raw UTF-8 text (matching `resend/resend-laravel`), while all other attachments are base64-encoded without line breaks and bounded by `mail.AttachmentLimit`.

### 4. Webhook forgery, replay, timing side channels, and DoS

- **Threat**: Forged webhook deliveries, replayed old or future-dated deliveries, timing attacks on HMAC comparison, malformed `svix-signature` lists causing panics or excessive CPU work, duplicate header smuggling, oversized bodies causing OOM, or accidental unauthenticated webhook acceptance when `RESEND_WEBHOOK_SECRET` is missing.
- **Mitigations**:
  - `WebhookVerifier` strips an optional `whsec_` prefix and strictly base64-decodes the secret, rejecting empty secrets, empty decoded key material, and invalid base64.
  - `svix-id`, `svix-timestamp`, and `svix-signature` headers are required and non-empty. HTTP header verification (`Verify(payload, http.Header)`) and the Laravel middleware reject duplicate values for any of these three headers.
  - `svix-timestamp` must be a strict base-10 integer (digits only, no floats, signs, whitespace, or scientific notation). Tolerance checks use overflow-safe signed arithmetic against `now +/- tolerance` (default 300 seconds; negative tolerance rejected).
  - Signatures are verified over `"{svix-id}.{svix-timestamp}.{raw_payload}"` using HMAC-SHA256 and compared in constant time (`subtle.ConstantTimeCompare`).
  - Space-separated signature lists are split safely (`strings.Cut`) without panicking on missing commas, ignore non-`v1` versions, cap candidate count (`MaxWebhookSignatures = 64`) to prevent CPU DoS, and evaluate all `v1` entries in constant time without leaking position via early exit.
  - The `laravelresend` webhook middleware bounds request body reads (`DefaultMaxBodyBytes = 1 << 20`, returning `413 Payload Too Large` when exceeded) and fails closed (`403 Forbidden`) when `WebhookSecret` is empty unless the application explicitly enables `AllowUnverifiedWebhooks` for local testing.

### 5. URL path injection and untrusted API response DoS

- **Threat**: Resource IDs containing `/`, `\`, `?`, `#`, `..`, `%`, or control characters alter API request paths; hostile or corrupted API responses consume unbounded memory or inject raw body content into error messages.
- **Mitigations**:
  - Every resource ID is validated as a non-empty path segment free of CR/LF/NUL, `/`, `\`, `?`, `#`, and `..` traversal before constructing URLs.
  - Endpoints accepting an ID or email address (`inboxes`, `contacts`, `suppressions`) reject path separators, query/fragment delimiters, and control characters, and safely encode path segments where required (`inboxes` uses percent-encoding matching `resend-php`).
  - API response body reads are bounded (`DefaultMaxResponseBytes = 10 << 20`, configurable via `WithMaxResponseBytes`), returning `ErrResponseTooLarge` when exceeded.
  - Unreadable responses from API key and webhook endpoints omit the response body and decoder details. Other unreadable response snippets are capped at 200 bytes and scrubbed of the configured API key.

## Fuzz testing

The fuzz targets exercise these code paths:

- `FuzzWebhookVerify`: Svix secret decoding, string header values, timestamp and signature parsing, and signing and verification.
- `FuzzParseErrorResponse`: untrusted HTTP status, `Content-Type`, and JSON/non-JSON API error body parsing.
- `FuzzValidateEmailRequest`: typed email recipient, subject and custom header validation, attachment metadata, base64, and size limits.
- `FuzzCredentialCollection`: API key and webhook pointer collection decoding, including case-variant keys and credential redaction.
- `FuzzNormalizeBaseURL`: base URL parsing and validation of schemes, hosts, userinfo, paths, queries, and fragments.
- `laravelresend.FuzzParseWebhookPayload`: UTF-8 and JSON envelope decoding, duplicate event type detection, and the typed event discriminator.

## Residual responsibilities for applications

Applications using `laravel-go-resend` must still:

1. Protect `RESEND_API_KEY` and `RESEND_WEBHOOK_SECRET` in secret management and rotate compromised credentials.
2. Deduplicate webhook deliveries in application listeners using `svix-id` (forwarded in every dispatched event's `Headers`).
3. Apply rate limiting at the reverse proxy or route middleware layer if exposed to public internet traffic.
4. Keep `AllowUnverifiedWebhooks` disabled (`false`, the default) outside local development and tests.
