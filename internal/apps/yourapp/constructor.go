package yourapp

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/quenbyako/core"
	"go.opentelemetry.io/contrib/bridges/otelslog"
)

// appParams holds every dependency and configuration value required to build an
// [App]. Its fields are populated through the functional options passed to
// [Build]. Collecting construction inputs in one private struct lets wire
// depend on a single parameter object instead of a long, order-sensitive
// argument list.
type appParams struct {
	observability core.Metrics
	jobs          []func(context.Context) error
}

// validate reports whether the collected parameters are sufficient to build the
// application. It runs before wire, so a failure aborts [Build] cheaply. Add
// required-field checks here as the application grows; returning a joined error
// (errors.Join) lets callers see every problem at once.
func (p *appParams) validate(context.Context) error { return nil }

// AppOpts configures [appParams] during [Build]. Options are the public surface
// of the package: callers describe what they want, construction stays private.
type AppOpts func(*appParams)

// WithObservability injects the metrics, logging and tracing provider. When
// omitted, a no-op provider is used and the application emits nothing.
func WithObservability(metrics core.Metrics) AppOpts {
	return func(p *appParams) { p.observability = metrics }
}

// WithJob registers a long-running task started when [App.Run] is called. Jobs
// run in parallel; the first job to fail cancels the rest.
func WithJob(job func(context.Context) error) AppOpts {
	return func(p *appParams) { p.jobs = append(p.jobs, job) }
}

// defaultParams returns the baseline parameters before any option is applied.
func defaultParams() appParams {
	return appParams{observability: core.NoopMetrics(), jobs: nil}
}

// Build assembles the application. It applies every option, validates the
// result, then hands the parameters to the wire-generated injector. Build is
// the only public entry point of this package.
func Build(ctx context.Context, opts ...AppOpts) (*App, error) {
	params := defaultParams()
	for _, opt := range opts {
		opt(&params)
	}

	if err := params.validate(ctx); err != nil {
		return nil, fmt.Errorf("validating params: %w", err)
	}

	return buildApp(ctx, &params)
}

// newLogger builds the structured-logging handler bridged to the injected
// observability provider, so records are exported through OpenTelemetry rather
// than a package-level global.
//
// It returns a slog.Handler, not a *slog.Logger: the project treats the Logger
// type as an error-prone interface and prefers passing the handler explicitly
// (see .golangci.yaml).
func newLogger(p *appParams) slog.Handler {
	return otelslog.NewHandler("yourapp", otelslog.WithLoggerProvider(p.observability))
}

// newApp is the wire provider that produces the final [App] from the collected
// parameters and the bridged logger.
func newApp(p *appParams, log slog.Handler) *App {
	return &App{jobs: p.jobs, log: log}
}
