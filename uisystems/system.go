package uisystems

import "github.com/mlange-42/ark/ecs"

type composedUISystem struct {
	options    composedUISystemOptions
	postUpdate WorldFunc
}
type composedUISystemOptions struct {
	initialize WorldFunc
	update     WorldFunc
	finalize   WorldFunc
}

func defaultComposedUISystemOptions() composedUISystemOptions {
	return composedUISystemOptions{
		initialize: noopWorldFunc,
		update:     noopWorldFunc,
		finalize:   noopWorldFunc,
	}
}

type CompositeOption func(options *composedUISystemOptions)

func CompositeUISystemWithInitialize(initialize WorldFunc) CompositeOption {
	return func(options *composedUISystemOptions) {
		options.initialize = initialize
	}
}

func CompositeUISystemWithUpdate(update WorldFunc) CompositeOption {
	return func(options *composedUISystemOptions) {
		options.update = update
	}
}
func CompositeUISystemWithFinalize(finalize WorldFunc) CompositeOption {
	return func(options *composedUISystemOptions) {
		options.finalize = finalize
	}
}
func NewCompositeUISystem(postUpdate WorldFunc, opts ...CompositeOption) UISystem {
	options := defaultComposedUISystemOptions()
	for _, opt := range opts {
		opt(&options)
	}
	return &composedUISystem{options: options, postUpdate: postUpdate}
}

func (s *composedUISystem) InitializeUI(w *ecs.World) {
	s.options.initialize(w)
}

func (s *composedUISystem) UpdateUI(w *ecs.World) {
	s.options.update(w)
}

func (s *composedUISystem) PostUpdateUI(w *ecs.World) {
	s.postUpdate(w)
}
func (s *composedUISystem) FinalizeUI(w *ecs.World) {
	s.options.finalize(w)
}
