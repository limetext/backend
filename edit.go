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
		invalid    bool
		composite  text.CompositeAction
		savedSel   text.RegionSet
		finalSel   text.RegionSet
		savedRegs  render.ViewRegionMap
		finalRegs  render.ViewRegionMap
		savedCount int
		command    string
		args       Args
		v          *View
		bypassUndo bool
	}
)

func newEdit(v *View) *Edit {
	ret := &Edit{
		v:          v,
		savedCount: v.ChangeCount(),
	}
	for _, r := range v.Sel().Regions() {
		ret.savedSel.Add(r)
	}
	ret.savedRegs = cloneViewRegionMap(v.regions)
	return ret
}

func cloneViewRegionMap(src render.ViewRegionMap) render.ViewRegionMap {
	if src == nil {
		return nil
	}
	dst := make(render.ViewRegionMap, len(src))
	for key, regions := range src {
		dst[key] = *regions.Clone()
	}
	return dst
}

func copyRegionSet(dst *text.RegionSet, src text.RegionSet) {
	dst.Clear()
	dst.AddAll(src.Regions())
}

func (e *Edit) saveFinalRegions() {
	copyRegionSet(&e.finalSel, *e.v.Sel())
	e.finalRegs = cloneViewRegionMap(e.v.regions)
}

func (e *Edit) restoreRegions(sel text.RegionSet, regs render.ViewRegionMap) {
	copyRegionSet(e.v.Sel(), sel)
	e.v.regions = cloneViewRegionMap(regs)
}

// Returns a string describing this Edit object. Should typically not be manually called.
func (e *Edit) String() string {
	return fmt.Sprintf("%s: %v, %v, %v", e.command, e.args, e.bypassUndo, e.composite)
}

// Applies the action of this Edit object. Should typically not be manually called.
func (e *Edit) Apply() {
	e.composite.Apply()
	e.restoreRegions(e.finalSel, e.finalRegs)
}

// Reverses the application of this Edit object. Should typically not be manually called.
func (e *Edit) Undo() {
	e.composite.Undo()
	e.restoreRegions(e.savedSel, e.savedRegs)
}
