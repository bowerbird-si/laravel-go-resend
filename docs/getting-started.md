# Getting started

This page shows how to add laravel-go-resend to a project and where to go from there.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-resend
```

Then follow the quick start in the [README](https://github.com/bowerbird-si/laravel-go-resend#quick-start).

## Laravel for Go

Register the package in your application's options:

```go
laravel.Options{
    Packages: []laravel.Package{laravelresend.New()},
}
```

Import `go.laravel.com` as `laravel` and `github.com/bowerbird-si/laravel-go-resend/laravelresend`.
Set `RESEND_API_KEY` to enable API calls. The package also checks the application's Resend
mail key and `SERVICES_RESEND_KEY`. With `MAIL_MAILER=resend`, `mail.Send` uses the adapter.
Call `mail.Use("resend").Send` to select Resend for one message, or `laravelresend.Client(ctx)`
to use the API client directly. Client resolution and mail delivery report a missing key when called.

Set `RESEND_WEBHOOK_SECRET` to receive signed deliveries on `POST /resend/webhook`. The route
runs without the browser session and CSRF middleware. Use `RESEND_ROUTES=false` to disable it,
`RESEND_PATH` to change its prefix, or `RESEND_DOMAIN` to restrict the host.
`RESEND_WEBHOOK_TOLERANCE` defaults to 300 seconds. Register listeners such as
`laravel.Listen(func(ctx context.Context, e laravelresend.EmailSent) error { ... })`
and use `e.Headers.SvixID` to deduplicate deliveries.

Pass a callback to `laravelresend.New` to set route middleware, the body size limit
(default 1 MiB), or client options. Laravel for Go uses this typed configuration and
environment variables in place of PHP's `vendor:publish --tag=resend-config` command.
A webhook without a configured signing secret receives HTTP 403 by default.
For local tests, `AllowUnverifiedWebhooks` lets the route accept unsigned requests
when the signing secret is empty.
