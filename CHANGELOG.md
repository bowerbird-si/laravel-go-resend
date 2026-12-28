# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-resend v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-resend@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-resend v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-resend v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-resend@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-resend v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-15

### Added

- Framework-free Resend API client with typed email and batch sends, resource services, pagination, contact imports, and classified errors.
- Laravel for Go integration with typed configuration, a Resend mail transport, idempotency keys, attachments, and validated delivery IDs.
- Svix webhook signature verification and typed Laravel events for known Resend webhook payloads.
- Credential redaction, redirect blocking, header validation, and byte limits for responses, attachments, multipart uploads, and webhook bodies.
- Full PHP parity verified against 234 shared fixtures from `resend/resend-php` v1.20.0 and `resend/resend-laravel` v1.7.0 (43 covered, 1 diverged).

### Differences from PHP

- Every non-2xx HTTP response returns an error, including unfamiliar provider error names.
- Typed email requests omit empty optional fields. The client uses a Go-specific User-Agent and normalizes query parameters.
- Laravel for Go uses typed configuration and requires signed webhooks by default.
