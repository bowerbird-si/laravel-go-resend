// Package laravelresend installs the Resend client, mail transport, and webhook
// endpoint in Laravel for Go. PHP equivalent: Resend\Laravel.
package laravelresend

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// ErrAPIKeyMissing reports that the client was requested without a configured
// API key. PHP equivalent: Resend\Laravel\Exceptions\ApiKeyIsMissing.
var ErrAPIKeyMissing = errors.New("missing Resend API key: set RESEND_API_KEY")

// Config controls the client, mail transport, and webhook route.
// PHP equivalent: config/resend.php.
type Config struct {
	// APIKey authenticates API requests. PHP equivalent: resend.api_key.
	APIKey string `json:"-"`
	// BaseURL overrides the API base URL. PHP equivalent: RESEND_BASE_URL.
	BaseURL string
	// Routes enables the built-in webhook route. PHP equivalent: resend.routes.
	Routes bool
	// Domain limits the route to a host. PHP equivalent: resend.domain.
	Domain string
	// Path is the prefix of the webhook route. PHP equivalent: resend.path.
	Path string
	// WebhookSecret holds the Svix signing secret. PHP equivalent: resend.webhook.secret.
	WebhookSecret string `json:"-"`
	// WebhookTolerance limits timestamp drift. PHP equivalent: resend.webhook.tolerance.
	WebhookTolerance time.Duration
	// Middleware runs before signature verification. PHP equivalent: resend.middleware.
	Middleware []web.Middleware `json:"-"`
	// MaxWebhookBodyBytes caps the body read. Zero permits only an empty body.
	// PHP equivalent: no package setting in config/resend.php.
	MaxWebhookBodyBytes int64
	// AllowUnverifiedWebhooks permits unsigned requests only when no secret is set.
	// PHP equivalent: running Resend\Laravel\Http\Controllers\WebhookController without its signature middleware.
	AllowUnverifiedWebhooks bool
	// ClientOptions customizes the client. A non-empty BaseURL takes precedence.
	// PHP equivalent: options to Resend::client.
	ClientOptions []resend.Option `json:"-"`
	// Clock supplies the verification time. PHP equivalent: the clock used by Resend\WebhookSignature::verify.
	Clock func() time.Time `json:"-"`
}

// DefaultConfig returns the defaults before applying application environment variables.
// PHP equivalent: the defaults in config/resend.php.
func DefaultConfig() Config {
	return Config{
		Routes: true, Path: "resend", WebhookTolerance: resend.DefaultWebhookTolerance,
		MaxWebhookBodyBytes: DefaultMaxBodyBytes,
	}
}

func (c Config) clone() Config {
	c.Middleware = slices.Clone(c.Middleware)
	c.ClientOptions = slices.Clone(c.ClientOptions)
	return c
}

func (c *Config) readEnv(env *config.Env) {
	c.APIKey = env.String("RESEND_API_KEY", "")
	c.BaseURL = env.String("RESEND_BASE_URL", "")
	c.Routes = env.Bool("RESEND_ROUTES", c.Routes)
	c.Domain = env.String("RESEND_DOMAIN", c.Domain)
	c.Path = env.String("RESEND_PATH", c.Path)
	c.WebhookSecret = env.String("RESEND_WEBHOOK_SECRET", "")
	c.WebhookTolerance = env.Value("RESEND_WEBHOOK_TOLERANCE", c.WebhookTolerance, func(raw string) (time.Duration, error) {
		seconds, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || seconds < 0 || seconds > int64(math.MaxInt64/time.Second) {
			return 0, errors.New("must be a nonnegative whole number of seconds representable as a time.Duration")
		}
		return time.Duration(seconds) * time.Second, nil
	})
}

// String formats the configuration with its credentials redacted.
// PHP equivalent: config/resend.php with the API key and signing secret hidden.
func (Config) String() string {
	return "laravelresend.Config{APIKey: [REDACTED], WebhookSecret: [REDACTED]}"
}

// GoString redacts the same config/resend.php values for Go syntax formatting.
func (c Config) GoString() string { return c.String() }

// Format redacts config/resend.php credentials for every fmt verb.
func (c Config) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, c.String()) }

// LogValue redacts config/resend.php credentials in structured logs.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
