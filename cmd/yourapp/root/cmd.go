// Package root implements the root command for the application.
package root

import (
	"context"
	"fmt"

	"github.com/quenbyako/core"

	"example.com/service-template/internal/apps/yourapp"
)

// Cmd is the action executed by the root command. It translates the parsed
// configuration into application options, builds the application, then runs it
// until the context is cancelled. The returned code is the process exit status.
func Cmd(ctx context.Context, appCtx core.AppContext[Config]) core.ExitCode {
	cfg := appCtx.Config()

	opts := []yourapp.AppOpts{
		yourapp.WithJob(cfg.GRPCPort.Serve),
		yourapp.WithJob(cfg.HTTPPort.Serve),
	}

	if metrics, ok := core.Observability(appCtx); ok {
		opts = append(opts, yourapp.WithObservability(metrics))
	}

	app, err := yourapp.Build(ctx, opts...)
	if err != nil {
		fmt.Println("failed to build app:", err) //nolint:forbidigo // no logger before build

		return 1
	}

	if err := app.Run(ctx); err != nil {
		fmt.Println("app stopped with error:", err) //nolint:forbidigo // logger already torn down

		return 1
	}

	return 0
}
