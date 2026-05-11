// Copyright 2013 The lime Authors.
// Use of this source code is governed by a 2-clause
// BSD-style license that can be found in the LICENSE file.

package backend

import (
	"fmt"

	"github.com/limetext/backend/render"
	"github.com/limetext/text"
)

type (
	// The Edit object is an internal type passed as an argument
	// to a TextCommand. All text operations need to be associated
	// with a valid Edit object.
	//
	// Think of it a bit like an SQL transaction.
	Edit struct {
		invalid     bool
		composite   text.CompositeAction
		savedSel    text.RegionSet
		savedRegs   render.ViewRegionMap
		appliedRegs render.ViewRegionMap
		savedCount  int
		command     string
		args        Args
		v           *View
		bypassUndo  bool
	}
)

func newEdit(v *View) *Edit {
	ret := &Edit{
		v:          v,
		savedCount: v.ChangeCount(),
		savedRegs:  v.cloneRegions(),
	}
	for _, r := range v.Sel().Regions() {
		ret.savedSel.Add(r)
	}
	return ret
}

// Returns a string describing this Edit object. Should typically not be manually called.
func (e *Edit) String() string {
	return fmt.Sprintf("%s: %v, %v, %v", e.command, e.args, e.bypassUndo, e.composite)
}

// Applies the action of this Edit object. Should typically not be manually called.
func (e *Edit) Apply() {
	e.composite.Apply()
	if e.appliedRegs != nil {
		e.v.restoreRegions(e.appliedRegs)
	}
}

// Reverses the application of this Edit object. Should typically not be manually called.
func (e *Edit) Undo() {
	e.composite.Undo()
	if e.savedRegs != nil {
		e.v.restoreRegions(e.savedRegs)
	}
	e.v.Sel().Clear()
	for _, r := range e.savedSel.Regions() {
		e.v.Sel().Add(r)
	}
}

func cloneViewRegions(regions render.ViewRegionMap) render.ViewRegionMap {
	ret := make(render.ViewRegionMap, len(regions))
	for key, value := range regions {
		ret[key] = *value.Clone()
	}
	return ret
}

func (v *View) cloneRegions() render.ViewRegionMap {
	v.lock.Lock()
	defer v.lock.Unlock()

	return cloneViewRegions(v.regions)
}

func (v *View) restoreRegions(regions render.ViewRegionMap) {
	v.lock.Lock()
	defer v.lock.Unlock()

	v.regions = cloneViewRegions(regions)
}
