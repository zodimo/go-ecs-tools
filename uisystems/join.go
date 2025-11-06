package uisystems

import (
	"github.com/mlange-42/ark/ecs"
)

var _ UISystem = (*uiSystemJoiner)(nil)

type UISystemJoinerOptions struct {
	InitializeUI JoinWorldFuncN
	UpdateUI     JoinWorldFuncN
	PostUpdateUI JoinWorldFuncN
	FinalizeUI   JoinWorldFuncN
}

type JoinerOption func(options *UISystemJoinerOptions)

func JoinerWithInitialize(initialize JoinWorldFuncN) JoinerOption {
	return func(options *UISystemJoinerOptions) {
		options.InitializeUI = initialize
	}
}

func JoinerWithUpdate(update JoinWorldFuncN) JoinerOption {
	return func(options *UISystemJoinerOptions) {
		options.UpdateUI = update
	}
}

func JoinerWithPostUpdate(postUpdate JoinWorldFuncN) JoinerOption {
	return func(options *UISystemJoinerOptions) {
		options.PostUpdateUI = postUpdate
	}
}

func JoinerWithFinalize(finalize JoinWorldFuncN) JoinerOption {
	return func(options *UISystemJoinerOptions) {
		options.FinalizeUI = finalize
	}
}

type uiSystemJoiner struct {
	options UISystemJoinerOptions
	systems []UISystem

	initializeFs []WorldFunc
	updateFs     []WorldFunc
	postUpdateFs []WorldFunc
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

func defaultPostUpdate(fs ...WorldFunc) WorldFunc {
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

func defaultOptions() UISystemJoinerOptions {
	return UISystemJoinerOptions{
		InitializeUI: defaultInitialize,
		UpdateUI:     defaultUpdate,
		PostUpdateUI: defaultPostUpdate,
		FinalizeUI:   defaultFinalize,
	}
}

func NewUISystemJoiner(systems []UISystem, opts ...JoinerOption) UISystem {
	if len(systems) == 0 {
		panic("uisystems is empty")
	}

	options := defaultOptions()
	for _, opt := range opts {
		opt(&options)
	}

	initializeFs := make([]WorldFunc, len(systems))
	updateFs := make([]WorldFunc, len(systems))
	postUpdateFs := make([]WorldFunc, len(systems))
	finalizeFs := make([]WorldFunc, len(systems))
	for i, system := range systems {
		initializeFs[i] = system.InitializeUI
		updateFs[i] = system.UpdateUI
		postUpdateFs[i] = system.PostUpdateUI
		finalizeFs[i] = system.FinalizeUI
	}

	return &uiSystemJoiner{
		options: options,
		systems: systems,

		initializeFs: initializeFs,
		updateFs:     updateFs,
		postUpdateFs: postUpdateFs,
		finalizeFs:   finalizeFs,
	}
}

func (j *uiSystemJoiner) InitializeUI(w *ecs.World) {
	j.options.InitializeUI(j.initializeFs...)
}

func (j *uiSystemJoiner) UpdateUI(w *ecs.World) {
	j.options.UpdateUI(j.updateFs...)
}

func (j *uiSystemJoiner) PostUpdateUI(w *ecs.World) {
	j.options.PostUpdateUI(j.postUpdateFs...)
}

func (j *uiSystemJoiner) FinalizeUI(w *ecs.World) {
	j.options.FinalizeUI(j.finalizeFs...)
}
