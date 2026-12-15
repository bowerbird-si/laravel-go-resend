# Configuration

Configure `laravelresend.Package` through `RESEND_*` environment variables and functional callbacks, or configure the framework-free core `resend.Client` directly with options.

## Environment variables and defaults

`laravelresend.DefaultConfig()` matches the defaults in `resend/resend-laravel`'s `config/resend.php`. When `Package.Register` runs, it reads environment variables first and then applies any callbacks passed to `laravelresend.New(...)`.

| `Config` field | Environment variable | Default | Notes |
| --- | --- | --- | --- |
| `APIKey` | `RESEND_API_KEY` | `""` | Falls back to `config.Mail.Resend.Key` and `SERVICES_RESEND_KEY` |
| `BaseURL` | `RESEND_BASE_URL` | `""` (`https://api.resend.com/`) | Bare hostnames get `https://` and a trailing `/` |
| `Routes` | `RESEND_ROUTES` | `true` | Mounts `POST /<Path>/webhook` named `resend.webhook` |
| `Domain` | `RESEND_DOMAIN` | `""` | Restricts the webhook route to a specific host when set |
| `Path` | `RESEND_PATH` | `"resend"` | Route prefix; `"resend"` yields `/resend/webhook` |
| `WebhookSecret` | `RESEND_WEBHOOK_SECRET` | `""` | Svix signing secret (`whsec_...` or raw base64) |
| `WebhookTolerance` | `RESEND_WEBHOOK_TOLERANCE` | `300s` | Non-negative integer seconds; drift window in both directions |
| `Middleware` | — | `nil` | Extra `web.Middleware` applied before signature verification |
| `MaxWebhookBodyBytes` | — | `1048576` (`1 MiB`) | Cap on incoming webhook request bodies; `0` allows only empty bodies |
| `AllowUnverifiedWebhooks` | — | `false` | Permits unsigned webhook requests only when `WebhookSecret` is empty |
| `ClientOptions` | — | `nil` | Passed to `resend.New` when lazily creating the client |
| `Clock` | — | `time.Now` | Custom clock for deterministic webhook timestamp checks in tests |

## Overriding settings in code

Pass one or more callbacks to `laravelresend.New`:

```go
laravelresend.New(func(cfg *laravelresend.Config) {
	cfg.Path = "mail-hooks"
	cfg.WebhookTolerance = 2 * time.Minute
	cfg.MaxWebhookBodyBytes = 512 << 10
})
```

To inspect the validated application configuration from a handler or listener, call `laravelresend.ConfigFrom(ctx)`. `Config` redacts `APIKey` and `WebhookSecret` in `fmt`, `slog`, and `json` output.

## Lazy API key resolution

An application can boot without `RESEND_API_KEY` (for example, a webhook-only worker or a test suite). Without a configured key, `laravelresend.Client(ctx)` and `Transport.Send` return `laravelresend.ErrAPIKeyMissing`. `laravelresend.MustClient(ctx)` panics with that error.

## Core client options

When using the root `resend` package directly, pass `resend.Option` values to `resend.New` or `resend.NewFromEnv`:

| Option | Default | Effect |
| --- | --- | --- |
| `resend.WithBaseURL(url)` | `https://api.resend.com/` | Overrides the API base URL; rejects userinfo, queries, fragments, and non-HTTP(S) schemes |
| `resend.WithHTTPClient(hc)` | 30s timeout client | Clones `hc` and enforces the no-redirect policy |
| `resend.WithUserAgent(ua)` | `laravel-go-resend/<Version>` | Sets the `User-Agent` header; rejects CR/LF/NUL |
| `resend.WithMaxResponseBytes(n)` | `10 MiB` | Bounds response body reads; oversized responses return `resend.ErrResponseTooLarge` |
| `resend.WithMaxAttachmentBytes(n)` | `40 MiB` | Bounds decoded attachment content and attachment JSON per send or batch, and complete multipart bodies |
