# Migrating from PHP

Map `resend/resend-php` v1.20.0 and `resend/resend-laravel` v1.7.0 calls, configuration keys, and webhook events to their Go equivalents, and review every deliberate difference.

## Sending mail: PHP vs Go

Before (PHP `resend/resend-laravel`):

```php
use Resend\Laravel\Facades\Resend;

$email = Resend::emails()->send([
    'from' => $fromAddress,
    'to' => [$recipientAddress],
    'subject' => 'Welcome',
    'html' => '<p>Hello</p>',
], ['idempotency_key' => 'welcome/42']);
```

After (Go `laravel-go-resend`):

```go
client, err := laravelresend.Client(ctx)
if err != nil {
	return err
}

email, err := client.Emails.Send(ctx, resend.SendEmailRequest{
	From:    fromAddress,
	To:      []string{recipientAddress},
	Subject: "Welcome",
	HTML:    "<p>Hello</p>",
}, resend.RequestOptions{IdempotencyKey: "welcome/42"})
```

## API and adapter mapping

| PHP (`resend-php` / `resend-laravel`) | Go (`resend` / `laravelresend`) |
| --- | --- |
| `Resend::client($apiKey)` | `resend.New(apiKey, opts...)` / `resend.NewFromEnv(opts...)` |
| `$client->emails->send($params, $opts)` | `client.Emails.Send(ctx, req, opts...)` |
| `$client->batch->send($items, $opts)` | `client.Batch.Send(ctx, reqs, opts...)` |
| `$client->domains->verify($id, $params)` | `client.Domains.Verify(ctx, id, params...)` |
| `$client->apiKeys->create($params)` | `client.APIKeys.Create(ctx, params)` |
| `$client->audiences->list($opts)` | `client.Audiences.List(ctx, opts...)` |
| `$client->contacts->topics->update($id, $topics)` | `client.Contacts.Topics.Update(ctx, id, topics)` |
| `$client->contacts->imports->create($params)` | `client.Contacts.Imports.Create(ctx, params)` (pass `resend.UploadFile`) |
| `$client->broadcasts->send($id, $params)` | `client.Broadcasts.Send(ctx, id, params)` |
| `$client->webhooks->rotateSigningSecret($id)` | `client.Webhooks.RotateSigningSecret(ctx, id)` |
| `Resend\WebhookSignature::verify(...)` | `resend.NewWebhookVerifier(secret, opts...).Verify(body, headers)` |
| `ResendServiceProvider` | `laravelresend.New(configure...)` in `laravel.Options.Packages` |
| `Resend\Laravel\Facades\Resend` | `laravelresend.Client(ctx)` / `laravelresend.MustClient(ctx)` |
| `Mail::mailer('resend')->send(...)` | `mail.Use("resend").Send(ctx, msg)` |
| `VerifyWebhookSignature` middleware | `laravelresend.NewVerifyWebhookSignature(verifier)` |
| `WebhookController::handleWebhook` | `laravelresend.WebhookHandler.Handle` |
| `Resend\Laravel\Events\EmailDelivered` | `laravelresend.EmailDelivered` (all 37 event types mapped 1:1) |
| `ApiKeyIsMissing` exception | `laravelresend.ErrAPIKeyMissing` |
| `ErrorException` | `*resend.APIError` (`errors.Is(err, resend.ErrAPI)`) |
| `UnserializableResponse` | `*resend.UnserializableResponseError` (`resend.ErrUnserializableResponse`) |
| `TransporterException` | `*resend.TransportError` (`resend.ErrTransport`) |
| `WebhookSignatureVerificationException` | `*resend.WebhookVerificationError` (`resend.ErrWebhookVerification`) |

## Configuration mapping

| PHP `config/resend.php` key | Go `laravelresend.Config` field | Env variable |
| --- | --- | --- |
| `resend.api_key` | `APIKey` | `RESEND_API_KEY` (fallback `config.Mail.Resend.Key`, `SERVICES_RESEND_KEY`) |
| `resend.routes` | `Routes` | `RESEND_ROUTES` |
| `resend.domain` | `Domain` | `RESEND_DOMAIN` |
| `resend.path` | `Path` | `RESEND_PATH` |
| `resend.webhook.secret` | `WebhookSecret` | `RESEND_WEBHOOK_SECRET` |
| `resend.webhook.tolerance` | `WebhookTolerance` | `RESEND_WEBHOOK_TOLERANCE` (seconds) |
| `resend.middleware` | `Middleware` | — |

## Deliberate differences from PHP

1. **Config publishing (`provider.publish_config`, `diverged`):** PHP's `ResendServiceProvider` publishes `config/resend.php` via `artisan vendor:publish --tag=resend-config`. Laravel for Go uses typed `laravelresend.Config` structs populated from `RESEND_*` environment variables and functional callbacks passed to `laravelresend.New(...)`.
2. **Webhook route fails closed without a secret:** When `RESEND_WEBHOOK_SECRET` is empty, `POST /resend/webhook` returns `403 Forbidden` by default rather than dispatching unverified events. Set `Config.AllowUnverifiedWebhooks = true` only in local development or tests where unsigned payloads are intended.
3. **Strict webhook parsing and duplicate-header rejection:** `WebhookVerifier` requires strict base64 secrets, strict base-10 integer timestamps, and unique `svix-id`, `svix-timestamp`, and `svix-signature` headers in HTTP requests. The Laravel handler rejects duplicate top-level `type` keys.
4. **Outbound safety limits:** The Go client rejects CR/LF/NUL header injection, unsafe resource IDs, non-HTTPS attachment URLs, and HTTP redirects (`ErrRedirectNotAllowed`), and bounds attachment and response body sizes.
5. **Typed `SendEmailRequest.ReplyTo`:** `ReplyTo` is `[]string` in Go (both single and multiple reply-to addresses are represented as a slice).
6. **HTTP error handling:** Every non-2xx HTTP status produces an error. For JSON responses with a 4xx or 5xx status, match `*resend.APIError` even when Resend returns an unfamiliar error name. Blocked redirects return a transport error. Unreadable credential responses omit their body from diagnostics.
7. **Request serialization:** Typed email requests omit empty optional fields via `omitempty`. The default User-Agent is `laravel-go-resend/<Version>` and you can override it with `WithUserAgent`. Go normalizes and encodes query parameters with `url.Values`, which can change their order and escaping.
8. **Mail response headers:** The transport reserves `X-Resend-Email-ID` for validated provider IDs, strips prior values from outbound requests, and rejects case-colliding custom headers.
