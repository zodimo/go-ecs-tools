package systems

import "github.com/mlange-42/ark/ecs"

type composedSystem struct {
	update  WorldFunc
	options composedSystemOptions
}

type composedSystemOptions struct {
	initialize WorldFunc
	finalize   WorldFunc
}
type CompositeOption func(options *composedSystemOptions)

func CompositeSystemWithInitialize(initialize WorldFunc) CompositeOption {
	return func(options *composedSystemOptions) {
		options.initialize = initialize
	}
}

func CompositeSystemWithFinalize(finalize WorldFunc) CompositeOption {
	return func(options *composedSystemOptions) {
		options.finalize = finalize
	}
}

func defaultComposedSystemOptions() composedSystemOptions {
	return composedSystemOptions{
		initialize: noopWorldFunc,
		finalize:   noopWorldFunc,
	}
}

func NewCompositeSystem(update WorldFunc, opts ...CompositeOption) System {
	options := defaultComposedSystemOptions()
	for _, opt := range opts {
		opt(&options)
	}
	return &composedSystem{
		options: options,
		update:  update,
	}
}

func (s *composedSystem) Initialize(w *ecs.World) {
	s.options.initialize(w)
}

func (s *composedSystem) Update(w *ecs.World) {
	s.update(w)
}

func (s *composedSystem) Finalize(w *ecs.World) {
	s.options.finalize(w)
}
