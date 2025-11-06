package systems

import (
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

// type System interface {
// 	Initialize(w *ecs.World) // Initialize the system.
// 	Update(w *ecs.World)     // Update the system.
// 	Finalize(w *ecs.World)   // Finalize the system.
// }

type System = app.System
type WorldFunc = func(w *ecs.World)
type JoinWorldFuncN = func(fs ...WorldFunc) WorldFunc

func noopWorldFunc(w *ecs.World) {}
