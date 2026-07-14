//go:build wireinject

// This file declares the dependency graph for [Build]. It is compiled only
// under the wireinject build tag, which is never used for real builds: wire
// reads it to generate wire_gen.go. Regenerate with `go generate ./...` (or
// `task generate`) after changing the provider set below.
package yourapp

import (
	"context"

	"github.com/goforj/wire"
)

// buildApp is the wire injector. Its body is replaced by generated code in
// wire_gen.go; the wire.Build call merely lists the providers wire should chain
// together to satisfy the (*App, error) result. Add a provider to this set to
// make it part of the graph.
func buildApp(context.Context, *appParams) (*App, error) {
	panic(wire.Build(
		newLogger,
		newApp,
	))
}
