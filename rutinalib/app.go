// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/gorutina/rutina/actions"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

type Application struct {
	state        *State
	routineCalls map[string]*int32
	tempDirValue atomic.Value
	Root         *Namespace
	Dir          string
}

func (a *Application) checkCalls(routineName string) error {
	calls, ok := a.routineCalls[routineName]
	if !ok {
		calls = new(int32)
		a.routineCalls[routineName] = calls
	}
	if atomic.AddInt32(calls, 1) >= 1000 {
		return fmt.Errorf("routine %q called too many times: possible cycle", routineName)
	}
	return nil
}

func (a *Application) prepareRun(routineName string) (*Routine, error) {
	if err := a.checkCalls(routineName); err != nil {
		return nil, err
	}
	routine, exists := a.Root.Routines[routineName]
	if !exists {
		return nil, fmt.Errorf("routine %q does not exist", routineName)
	}
	return routine, nil
}

func (a *Application) run(routine *Routine, flags map[string]any) (any, error) {
	var action actions.Action
	if routine.Steps != nil {
		action = &routine.ActionSteps
	}
	n := a.Root
	if routine.namespace != nil {
		n = routine.namespace
	}
	macros := map[string]Macro{}
	n.collectMacros("", macros)
	initialState := composeState(a, n).
		WithMacros(macros).
		With("flags", flags).
		With("layers", n.activeLayers)

	returnState, r, err := runAction(action, &routine.ActionOptions, initialState)
	extra := getExtra(returnState)
	deferred := *extra.deferred
	for len(deferred) > 0 {
		n := len(deferred) - 1
		current := deferred[n]
		state := *returnState
		for name, ptr := range current.declarations {
			state.WithLocalVar(name, *ptr)
		}
		_, v, err := runSteps(deferred[n].steps, &state)
		if err != nil {
			return v, err
		}
		deferred = deferred[:n]
	}
	return r, err
}

func (a *Application) Run(routineName string, flags map[string]any) error {
	defer actions.Cleanup()
	routine, err := a.prepareRun(routineName)
	if err != nil {
		return err
	}
	_, err = a.run(routine, flags)
	if errors.Is(err, actions.ErrReturn) {
		err = nil
	}
	return err
}

func (n *Namespace) collectMacros(prefix string, dst map[string]Macro) {
	for name, m := range n.Macros {
		dst[prefix+name] = m
	}
	for name, child := range n.childNamespaces {
		prefix := name
		if prefix != "" {
			prefix = "." + name
		}
		prefix += "."
		child.collectMacros(prefix, dst)
	}
}

func (n *Namespace) loadVariables(overrides func(*map[string]any) error) error {
	state := composeState(nil, n)
	state.SetResolving(true)
	if err := n.resolveMeta(state); err != nil {
		return err
	}
	if err := n.resolveVariables(state); err != nil {
		return err
	}
	for name := range n.Variables {
		value := n.resolvedVariables[name]
		_, ok := n.VariableRules[name]
		if ok {
			n.VariableRules[name].Default = value
			continue
		}
		n.VariableRules[name] = &VariableRule{
			Type:    VariableTypeRaw,
			Default: value,
		}
	}
	for name, variable := range n.VariableRules {
		if variable.Default != nil || variable.ImplicitNull {
			n.runtimeVariables[name] = variable.Default
		}
	}
	clear(n.resolvedVariables)
	if overrides != nil {
		err := overrides(&n.runtimeVariables)
		if err != nil {
			return err
		}
	}
	return checkVariableLike("variable", n.VariableRules, n.runtimeVariables)
}

func isMetaID(name string) bool {
	nameRunes := []rune(name)
	if len(nameRunes) == 0 {
		return false
	}
	if first := nameRunes[0]; !unicode.IsLetter(first) || unicode.IsLower(first) {
		return false
	}
	if len(nameRunes) == 1 {
		return true
	}
	return !slices.ContainsFunc(nameRunes[1:], func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func (n *Namespace) metaValue(name string, state *State) (any, error) {
	if value, ok := n.runtimeMetaProps[name]; ok {
		return value, nil
	}
	expr, ok := n.Meta[name]
	if !ok {
		return nil, nil
	}
	n.metaResolving[name] = struct{}{}
	defer delete(n.metaResolving, name)
	value, err := EvalOrZero(expr, state)
	if err != nil {
		return nil, err
	}
	n.runtimeMetaProps[name] = value
	return value, nil
}

func (n *Namespace) resolveMeta(state *State) error {
	for _, name := range slices.Sorted(maps.Keys(n.Meta)) {
		if _, ok := n.metaResolving[name]; ok {
			continue
		}
		if _, err := n.metaValue(name, state); err != nil {
			return err
		}
	}
	return nil
}

func (n *Namespace) variableValue(name string, state *State) (any, error) {
	if value, ok := n.resolvedVariables[name]; ok {
		return value, nil
	}
	expr, ok := n.Variables[name]
	if !ok {
		return nil, nil
	}
	n.variablesResolving[name] = struct{}{}
	defer delete(n.variablesResolving, name)
	value, err := EvalOrZero(expr, state)
	if err != nil {
		return nil, err
	}
	n.resolvedVariables[name] = value
	return value, nil
}

func (n *Namespace) resolveVariables(state *State) error {
	names := make([]string, 0, len(n.Variables))
	for name := range n.Variables {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, ok := n.variablesResolving[name]; ok {
			continue
		}
		if _, err := n.variableValue(name, state); err != nil {
			return err
		}
	}
	return nil
}

func (p *FileProcessor) LoadApp(state *State, dir string, files []string, environ []string) (*Application, error) {
	// err := EnsureDependencies(ctx, manifest, false)
	// if err != nil {
	// 	return nil, err
	// }
	scanner := p.NewScanner()
	var layers []string
	for _, raw := range environ {
		kv := strings.SplitN(raw, "=", 2)
		if kv[0] != "RUTINA_LAYER" {
			continue
		}
		extraLayers, err := parseList(kv[1], parseString)
		if err != nil {
			return nil, err
		}
		layers = append(layers, sanitizeSuppliedLayers(extraLayers)...)
		break
	}
	root, err := scanner.ScanRoot(dir, files, layers, map[string]struct{}{dir: {}})
	if err != nil {
		return nil, err
	}
	err = root.loadVariables(func(variables *map[string]any) error {
		for _, env := range environ {
			raw, found := strings.CutPrefix(env, "RUTINA_VAR_")
			if !found {
				continue
			}
			kv := strings.SplitN(raw, "=", 2)
			variable, ok := root.VariableRules[kv[0]]
			if !ok {
				continue
			}
			v, err := ParseVariable(kv[1], variable.Type)
			if err != nil {
				return fmt.Errorf("parse variable %q: %w", kv[0], err)
			}
			(*variables)[kv[0]] = v
		}
		return ApplyNamespaceVariables("", root, scanner, map[string]struct{}{dir: {}})
	})
	if err != nil {
		return nil, err
	}
	return &Application{
		state:        state,
		routineCalls: map[string]*int32{},
		Root:         root,
		Dir:          dir,
	}, nil
}

func ApplyNamespaceVariables(parent string, namespace *Namespace, scanner *Scanner, visited map[string]struct{}) error {
	for name, include := range namespace.Includes {
		child, childVisited, err := applyInclude(scanner, namespace, name, include, visited)
		path := name
		if parent != "" {
			path = parent + "." + name
		}
		if err != nil {
			return fmt.Errorf("namespace %s: %w", path, err)
		}
		namespace.childNamespaces[name] = child
		err = child.loadVariables(func(m *map[string]any) error {
			variables, err := EvalOrFunc(include.Variables, func() map[string]any { return map[string]any{} }, composeState(nil, namespace))
			if err != nil {
				return err
			}
			maps.Copy(*m, variables)
			return nil
		})
		if err != nil {
			return fmt.Errorf("namespace %s: %w", path, err)
		}
		if err := ApplyNamespaceVariables(path, child, scanner, childVisited); err != nil {
			return err
		}
	}
	return nil
}

func applyInclude(scanner *Scanner, parent *Namespace, name string, include *Include, visited map[string]struct{}) (*Namespace, map[string]struct{}, error) {
	source, err := EvalOrZero(include.Source, composeState(nil, parent))
	if err != nil {
		return nil, nil, err
	}
	if err := checkIncludePath(source); err != nil {
		return nil, nil, err
	}
	if !isRelativeIncludePath(source) {
		return nil, nil, fmt.Errorf("namespace source for %q must begin with ./ or ../", name)
	}
	includeDir := filepath.Join(parent.dir, source)
	if err := checkIncludeCycle(includeDir, parent.dir, visited); err != nil {
		return nil, nil, err
	}
	childVisited := maps.Clone(visited)
	childVisited[includeDir] = struct{}{}
	layers, err := includeLayers(include, parent)
	if err != nil {
		return nil, nil, err
	}
	files, err := LoadCurrentDir(scanner.index.fs, includeDir)
	if err != nil {
		return nil, nil, err
	}
	roots, err := scanner.ScanDir(includeDir, files, layers, childVisited)
	if err != nil {
		return nil, nil, err
	}
	flattenRoutines, err := EvalOrStatic(include.FlattenRoutines, false, composeState(nil, parent))
	if err != nil {
		return nil, nil, err
	}
	commands, err := EvalOrStatic(include.Commands, true, composeState(nil, parent))
	if err != nil {
		return nil, nil, err
	}
	n := NewNamespace(includeDir)
	n.activeLayers = append([]string(nil), layers...)
	n.scannedLayers = roots
	if err := applyIncludeLayers(parent, name, n, flattenRoutines, commands); err != nil {
		return nil, nil, err
	}
	return n, childVisited, nil
}

func applyIncludeLayers(parent *Namespace, name string, n *Namespace, flattenRoutines, commands bool) error {
	for _, layer := range append([]string{""}, n.activeLayers...) {
		current := n.scannedLayers[layer]
		if current == nil {
			continue
		}
		current.activeLayers = n.activeLayers
		if err := n.mergeFrom(current, name, true, true, flattenRoutines); err != nil {
			return err
		}
	}
	for commandName, routine := range n.Routines {
		if routine == nil {
			continue
		}
		n.Commands[commandName] = struct{}{}
	}
	if err := mergeMaps("routine", "", parent.Routines, n.Routines, false); err != nil {
		return err
	}
	if commands {
		for commandName := range n.Commands {
			if parent.Routines[commandName] != nil {
				parent.Commands[commandName] = struct{}{}
			}
		}
	}
	return nil
}

func includeLayers(include *Include, parent *Namespace) ([]string, error) {
	if include.Layers == nil {
		return append([]string(nil), parent.activeLayers...), nil
	}
	layers, err := EvalOrZero(include.Layers, composeState(nil, parent))
	if err != nil {
		return nil, err
	}
	return sanitizeSuppliedLayers(layers), nil
}

func sanitizeSuppliedLayers(layers []string) []string {
	out := make([]string, 0, len(layers))
	seenLayers := map[string]struct{}{}
	for _, layer := range layers {
		if layer == "" {
			continue
		}
		if _, exists := seenLayers[layer]; exists {
			continue
		}
		out = append(out, layer)
		seenLayers[layer] = struct{}{}
	}
	return out
}
