package laravelresend

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"weak"

	resend "github.com/bowerbird-si/laravel-go-resend"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const mailerName = "resend"

// Package installs Resend in a Laravel for Go application. The zero value
// installs the default configuration. PHP equivalent: Resend\Laravel\ResendServiceProvider.
type Package struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Package)(nil)

// New creates a package and applies each configuration callback after reading
// the application environment. PHP equivalent: Resend\Laravel\ResendServiceProvider.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: append([]func(*Config){}, configure...)}
}

// Registrars have no accessor for existing registrations. Track them by
// identity without retaining them after the application has been built.
var registered sync.Map

// Register installs per-application services, the resend mailer, and the optional
// bare webhook route. Call Register sequentially during application setup.
// PHP equivalent: ResendServiceProvider::register and ::boot.
func (p *Package) Register(app *laravel.Registrar) error {
	key := weak.Make(app)
	if _, ok := registered.Load(key); ok {
		return nil
	}

	cfg := DefaultConfig()
	cfg.readEnv(app.Env())
	if err := app.Env().Err(); err != nil {
		return err
	}
	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg)
		}
	}
	cfg.APIKey = cmp.Or(cfg.APIKey, app.Config().Mail.Resend.Key, app.Env().String("SERVICES_RESEND_KEY", ""))
	cfg = cfg.clone()

	verifier, err := cfg.verifier()
	if err != nil {
		return fmt.Errorf("laravelresend: %w", err)
	}

	svc := &service{config: cfg}
	svc.client = sync.OnceValues(func() (*resend.Client, error) {
		if cfg.APIKey == "" {
			return nil, ErrAPIKeyMissing
		}
		options := cfg.ClientOptions
		if cfg.BaseURL != "" {
			options = append(append([]resend.Option{}, options...), resend.WithBaseURL(cfg.BaseURL))
		}
		return resend.New(cfg.APIKey, options...)
	})
	svc.transport = &Transport{client: svc.client}

	if _, loaded := registered.LoadOrStore(key, struct{}{}); loaded {
		return nil
	}
	runtime.AddCleanup(app, func(key weak.Pointer[laravel.Registrar]) { registered.Delete(key) }, key)
	app.Services(svc)
	app.Mailer(mailerName, svc.transport)
	if cfg.Routes {
		app.Bare(func(router *routing.Router, _ *config.Config) {
			handler := WebhookHandler{
				MaxBodyBytes:            cfg.MaxWebhookBodyBytes,
				AllowUnverifiedWebhooks: cfg.AllowUnverifiedWebhooks && verifier == nil,
			}
			router = router.Middleware(cfg.Middleware...)
			if cfg.Domain != "" {
				router = router.Domain(cfg.Domain)
			}
			route := router.Post(webhookPath(cfg.Path), handler.Handle).Name("resend.webhook")
			if verifier != nil {
				route.Middleware(NewVerifyWebhookSignature(verifier).WithMaxBodyBytes(cfg.MaxWebhookBodyBytes))
			}
			// Typed routes parse input before invoking their handlers. Consume the
			// raw body here so the endpoint owns JSON decoding and its 400 response.
			route.Middleware(web.MiddlewareFunc(func(r *web.Request, _ web.Next) *web.Response {
				return handler.Handle(r)
			}))
		})
	}
	return nil
}

func (c Config) verifier() (*resend.WebhookVerifier, error) {
	if c.WebhookTolerance < 0 {
		return nil, errors.New("webhook tolerance must be nonnegative")
	}
	if c.MaxWebhookBodyBytes < 0 {
		return nil, errors.New("maximum webhook body size must be nonnegative")
	}
	if c.BaseURL != "" {
		// Use the core URL validation without resolving the application's client.
		if _, err := resend.New("validation", resend.WithBaseURL(c.BaseURL)); err != nil {
			return nil, err
		}
	}
	if c.WebhookSecret == "" {
		return nil, nil
	}
	options := []resend.WebhookOption{resend.WithWebhookTolerance(c.WebhookTolerance)}
	if c.Clock != nil {
		options = append(options, resend.WithWebhookClock(c.Clock))
	}
	return resend.NewWebhookVerifier(c.WebhookSecret, options...)
}

func webhookPath(prefix string) string {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		return "/webhook"
	}
	return "/" + prefix + "/webhook"
}

type service struct {
	config    Config
	client    func() (*resend.Client, error)
	transport *Transport
}

// Client resolves the application's Resend client, reporting [ErrAPIKeyMissing]
// if no key was configured. PHP equivalent: Resend\Laravel\Facades\Resend.
func Client(ctx context.Context) (*resend.Client, error) {
	return laravel.ServicesOf[*service](ctx).client()
}

// MustClient resolves the application's client or panics on configuration error.
// PHP equivalent: resolving Resend\Laravel\Facades\Resend, which throws on error.
func MustClient(ctx context.Context) *resend.Client {
	client, err := Client(ctx)
	if err != nil {
		panic(err)
	}
	return client
}

// ConfigFrom returns a copy of the application's Resend settings.
// PHP equivalent: config('resend').
func ConfigFrom(ctx context.Context) Config {
	return laravel.ServicesOf[*service](ctx).config.clone()
}

// TransportFrom returns the application's registered Resend mail transport.
// PHP equivalent: Mail::mailer('resend')->getSymfonyTransport().
func TransportFrom(ctx context.Context) *Transport {
	return laravel.ServicesOf[*service](ctx).transport
}
