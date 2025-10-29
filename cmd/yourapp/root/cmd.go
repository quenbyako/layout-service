package root

import (
	"context"
	"fmt"

	"github.com/quenbyako/core"

	"service-template/internal/apps/yourapp"
)

func Cmd(ctx context.Context, appCtx core.AppContext[Config]) core.ExitCode {
	cfg := appCtx.Config()

	opts := []yourapp.NewOption{}

	if metrics, ok := core.Observability(appCtx); ok {
		opts = append(opts, yourapp.WithObservability(metrics))
	}

	_ = yourapp.New(ctx, opts...)

	jobs := []func(context.Context) error{
		cfg.GrpcPort.Serve,
		cfg.HttpPort.Serve,
	}

	if err := core.RunJobs(ctx, jobs...); err != nil {
		fmt.Println("Oopsie: ", err)

		return 1
	}

	return 0
}
