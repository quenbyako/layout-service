// Package root implements the root command for the application.
package root

import (
	"context"
	"fmt"

	"github.com/quenbyako/core"
	"go.opentelemetry.io/otel/log"

	"example.com/service-template/internal/apps/yourapp"
)

func Cmd(ctx context.Context, appCtx core.AppContext[Config]) core.ExitCode {
	cfg := appCtx.Config()

	opts := []yourapp.NewOption{}

	metrics, ok := core.Observability(appCtx)
	if ok {
		opts = append(opts, yourapp.WithObservability(metrics))
	}

	_, err := yourapp.New(ctx, opts...)
	if err != nil {
		fmt.Println("Failed to create app: ", err) //nolint:forbidigo

		return 1
	}

	jobs := []func(context.Context) error{
		cfg.GRPCPort.Serve,
		cfg.HTTPPort.Serve,
	}

	if err := core.RunJobs(ctx, jobs...); err != nil {
		metrics.Logger("cmd").Emit(ctx, log.Record{})

		return 1
	}

	return 0
}
