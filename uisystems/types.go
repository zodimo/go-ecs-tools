package uisystems

import (
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

// UISystem is the interface for ECS systems that display UI in an independent graphics step.
//
// See also [System] for normal systems.
//
//	type UISystem interface {
//		InitializeUI(w *ecs.World) // InitializeUI the system.
//		UpdateUI(w *ecs.World)     // UpdateUI/update the system.
//		PostUpdateUI(w *ecs.World) // PostUpdateUI does the final part of updating, e.g. update the GL window.
//		FinalizeUI(w *ecs.World)   // FinalizeUI the system.
//	}

type UISystem = app.UISystem
type WorldFunc = func(w *ecs.World)
type JoinWorldFuncN = func(fs ...WorldFunc) WorldFunc

func noopWorldFunc(w *ecs.World) {}
