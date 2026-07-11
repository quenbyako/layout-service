// Package yourapp implements the primary application constructor and runtime
// lifecycle.
package yourapp

import (
	"context"

	"github.com/quenbyako/core"
)

type newParams struct {
	observability core.Metrics
}

func (p *newParams) validate() error {
	return nil
}

type NewOption func(*newParams)

func WithObservability(metrics core.Metrics) NewOption {
	return func(p *newParams) { p.observability = metrics }
}

func New(ctx context.Context, opts ...NewOption) (*App, error) {
	params := newParams{
		observability: core.NoopMetrics(),
	}
	for _, opt := range opts {
		opt(&params)
	}

	if err := params.validate(); err != nil {
		return nil, err
	}

	return &App{}, nil
}
