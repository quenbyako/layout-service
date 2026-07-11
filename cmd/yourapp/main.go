package main

import (
	"os"

	"example.com/service-template/cmd/yourapp/root"
	"github.com/quenbyako/core"
	"github.com/quenbyako/core/contrib/runtime"
)

//nolint:gochecknoglobals // ldflags doesn't work with constants
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	ctx, cancel := core.BuildContext(
		core.NewAppName("your-app", "Your Application"),
		core.NewVersion(version, commit, date),
		core.PipelineFromFiles(os.Stdin, os.Stdout, os.Stderr),
	)
	defer cancel()

	os.Exit(int(runtime.Run(root.Cmd)(ctx, os.Args[1:])))
}
