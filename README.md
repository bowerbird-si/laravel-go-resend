# laravel-go-resend

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-resend/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-resend/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-resend) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-resend/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20234%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`resend/resend-laravel`](https://github.com/resend/resend-laravel): a Resend API client and webhook verifier based on [`resend/resend-php`](https://github.com/resend/resend-php) v1.20.0. Community package, not affiliated with Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-resend
```

```go
package resend_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/bowerbird-si/laravel-go-resend"
)

func Example() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"example-email"}`)
	}))
	defer server.Close()

	client, err := resend.New("example-key", resend.WithBaseURL(server.URL))
	if err != nil {
		fmt.Println(err)
		return
	}
	email, err := client.Emails.Send(context.Background(), resend.SendEmailRequest{
		From: "sender@example.com",
		To:   []string{"recipient@example.test"},
		Text: "Hello from Resend.",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(email.ID)
	// Output: example-email
}
```

The example uses a local HTTP server. CI runs it from [`example_test.go`](example_test.go).

## PHP parity

<!-- kit:parity -->
Follows [resend/resend-laravel](https://github.com/resend/resend-laravel) 1.7.0 (commit `7d046f4bdf13`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 44 | 42 | 2 | 0 | 234 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-resend/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

The Go client returns an error for every non-2xx HTTP response, including JSON errors with unfamiliar names. It refuses redirects, omits unreadable response bodies from credential endpoints, and bounds response bodies, attachment content and attachment JSON, and multipart uploads. It validates resource paths, email headers, attachment metadata, and webhook headers before use.

Typed email requests omit empty optional fields using `omitempty`. The default User-Agent is `laravel-go-resend/<Version>`. Query parameters are normalized and encoded with Go's `url.Values`, so their order and escaping can differ from PHP.

Laravel for Go applications configure Resend with a typed Go `Config` and `RESEND_*` environment variables. PHP's `vendor:publish --tag=resend-config` command has no Go equivalent. The webhook route requires a signing secret by default. Local tests can explicitly enable `AllowUnverifiedWebhooks` when no signing secret is set.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-resend/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-resend` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
55 tests · 234 PHP fixtures · 6 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-resend`](https://github.com/bowerbird-si/laravel-rust-resend): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [resend/resend-php](https://github.com/resend/resend-php) and [resend/resend-laravel](https://github.com/resend/resend-laravel). Their licence notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
