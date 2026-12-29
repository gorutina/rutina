// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"context"

	. "github.com/gorutina/rutina/states"
)

const contextIDExtra = "extra"

type extraState struct {
	app      *Application
	deferred *[]*Deferred
}

func getExtra(state *State) *extraState {
	return state.Value(contextIDExtra).(*extraState)
}

func composeState(app *Application, namespace *Namespace) *State {
	var routineDir, entryDir string
	var state *State
	if app != nil {
		entryDir = app.Root.dir
		state = app.state
	} else {
		state = NewState(context.Background())
	}
	if namespace != nil {
		routineDir = namespace.dir
	}
	return state.
		WithCtx(context.WithValue(state, contextIDExtra, &extraState{
			app:      app,
			deferred: new([]*Deferred),
		})).
		WithDirs(routineDir, entryDir).
		WithMeta(namespace.runtimeMetaProps, namespace.resolveMeta).
		WithGlobalVars(namespace.resolvedVariables, namespace.resolveVariables)
}
