package systems

import (
	"github.com/mlange-42/ark/ecs"
)

var _ System = (*systemJoiner)(nil)

type SystemJoinerOptions struct {
	Initialize JoinWorldFuncN
	Update     JoinWorldFuncN
	Finalize   JoinWorldFuncN
}

type Option func(options *SystemJoinerOptions)

func WithInitialize(initialize JoinWorldFuncN) Option {
	return func(options *SystemJoinerOptions) {
		options.Initialize = initialize
	}
}

func WithUpdate(update JoinWorldFuncN) Option {
	return func(options *SystemJoinerOptions) {
		options.Update = update
	}
}

func WithFinalize(finalize JoinWorldFuncN) Option {
	return func(options *SystemJoinerOptions) {
		options.Finalize = finalize
	}
}

type systemJoiner struct {
	options SystemJoinerOptions
	systems []System

	initializeFs []WorldFunc
	updateFs     []WorldFunc
	finalizeFs   []WorldFunc
}

func defaultInitialize(fs ...WorldFunc) WorldFunc {
	return func(w *ecs.World) {
		for _, f := range fs {
			f(w)
		}
	}
}

func defaultUpdate(fs ...WorldFunc) WorldFunc {
	return func(w *ecs.World) {
		for _, f := range fs {
			f(w)
		}
	}
}

func defaultFinalize(fs ...WorldFunc) WorldFunc {
	return func(w *ecs.World) {
		for _, f := range fs {
			f(w)
		}
	}
}

func defaultOptions() SystemJoinerOptions {
	return SystemJoinerOptions{
		Initialize: defaultInitialize,
		Update:     defaultUpdate,
		Finalize:   defaultFinalize,
	}
}

func NewSystemJoiner(systems []System, opts ...Option) System {
	if len(systems) == 0 {
		panic("systems is empty")
	}

	options := defaultOptions()
	for _, opt := range opts {
		opt(&options)
	}

	initializeFs := make([]WorldFunc, len(systems))
	updateFs := make([]WorldFunc, len(systems))
	finalizeFs := make([]WorldFunc, len(systems))
	for i, system := range systems {
		initializeFs[i] = system.Initialize
		updateFs[i] = system.Update
		finalizeFs[i] = system.Finalize
	}

	return &systemJoiner{
		options: options,
		systems: systems,

		initializeFs: initializeFs,
		updateFs:     updateFs,
		finalizeFs:   finalizeFs,
	}
}

func (j *systemJoiner) Initialize(w *ecs.World) {
	j.options.Initialize(j.initializeFs...)
}

func (j *systemJoiner) Update(w *ecs.World) {
	j.options.Update(j.updateFs...)
}

func (j *systemJoiner) Finalize(w *ecs.World) {
	j.options.Finalize(j.finalizeFs...)
}
