// Copyright 2014 The lime Authors.
// Use of this source code is governed by a 2-clause
// BSD-style license that can be found in the LICENSE file.

package backend

import (
	"reflect"
	"testing"

	"github.com/limetext/text"
)

func TestUndoStackIndex(t *testing.T) {
	us := UndoStack{}

	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	if i := us.index(-1, false); i != 0 {
		t.Errorf("Expected 0, but it got %d", i)
	}
}

func TestUndoStackAdd(t *testing.T) {
	us := UndoStack{}

	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	if us.Position() != 2 {
		t.Errorf("Expected the UndoStack positon to be 2, but it was %d", us.Position())
	}
	if len(us.actions) != 2 {
		t.Errorf("Expected the UndoStack to only contain 2 things, but it had %d", len(us.actions))
	}

	us.Undo(false)
	us.Undo(false)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	if us.Position() != 1 {
		t.Errorf("Expected the UndoStack positon to be 1, but it was %d", us.Position())
	}
	if len(us.actions) != 1 {
		t.Errorf("Expected the UndoStack to only contain 1 thing, but it had %d", len(us.actions))
	}
}

func TestUndoStackUndo(t *testing.T) {
	us := UndoStack{}
	us.Undo(false)

	if us.Position() != 0 {
		t.Errorf("Expected the UndoStack positon to be 0, but it was %d", us.Position())
	}

	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	us.Undo(false)

	if us.Position() != 1 {
		t.Errorf("Expected the UndoStack positon to be 1, but it was %d", us.Position())
	}
	if len(us.actions) != 2 {
		t.Errorf("Expected the UndoStack to only contain 2 things, but it had %d", len(us.actions))
	}
}

func TestUndoStackRedo(t *testing.T) {
	us := UndoStack{}
	us.Redo(false)

	if us.Position() != 0 {
		t.Errorf("Expected the UndoStack positon to be 0, but it was %d", us.Position())
	}

	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	us.Undo(false)
	us.Redo(false)

	if us.Position() != 2 {
		t.Errorf("Expected the UndoStack positon to be 1, but it was %d", us.Position())
	}
	if len(us.actions) != 2 {
		t.Errorf("Expected the UndoStack to only contain 2 things, but it had %d", len(us.actions))
	}
}

func TestUndoStackGlueFrom(t *testing.T) {
	us := UndoStack{}

	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	e = v.BeginEdit()
	v.Erase(e, text.Region{})
	v.EndEdit(e)
	us.Add(e)

	us.GlueFrom(1)

	if us.Position() != 2 {
		t.Errorf("Expected the UndoStack positon to be 2, but it was %d", us.Position())
	}
	if len(us.actions) != 2 {
		t.Errorf("Expected the UndoStack to only contain 2 things, but it had %d", len(us.actions))
	}

	us.GlueFrom(10)

	if us.Position() != 2 {
		t.Errorf("Expected the UndoStack positon to be 2, but it was %d", us.Position())
	}
	if len(us.actions) != 2 {
		t.Errorf("Expected the UndoStack to only contain 2 things, but it had %d", len(us.actions))
	}
}

func TestUndoStackRestoresViewRegions(t *testing.T) {
	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Insert(e, 0, "abcdef")
	v.EndEdit(e)

	const key = "test"
	original := []text.Region{{A: 1, B: 3}, {A: 4, B: 6}}
	v.AddRegions(key, original, "scope", "icon", 0)

	e = v.BeginEdit()
	v.Erase(e, text.Region{A: 0, B: v.Size()})
	v.EndEdit(e)

	afterErase := v.GetRegions(key)
	if reflect.DeepEqual(afterErase, original) {
		t.Fatalf("expected edit to adjust regions before undo, got unchanged regions %v", afterErase)
	}

	v.undoStack.Undo(true)
	if got := v.GetRegions(key); !reflect.DeepEqual(got, original) {
		t.Fatalf("expected undo to restore regions %v, got %v", original, got)
	}

	v.undoStack.Redo(true)
	if got := v.GetRegions(key); !reflect.DeepEqual(got, afterErase) {
		t.Fatalf("expected redo to restore edited regions %v, got %v", afterErase, got)
	}
}

func TestUndoStackGlueFromRestoresViewRegions(t *testing.T) {
	w := GetEditor().NewWindow()
	defer w.Close()

	v := w.NewFile()
	defer func() {
		v.SetScratch(true)
		v.Close()
	}()

	e := v.BeginEdit()
	v.Insert(e, 0, "abcdef")
	v.EndEdit(e)

	mark := v.undoStack.Position()

	const key = "test"
	original := []text.Region{{A: 1, B: 3}, {A: 4, B: 6}}
	v.AddRegions(key, original, "scope", "icon", 0)

	e = v.BeginEdit()
	v.Erase(e, text.Region{A: 1, B: 2})
	v.EndEdit(e)

	e = v.BeginEdit()
	v.Insert(e, 2, "Z")
	v.EndEdit(e)

	final := v.GetRegions(key)
	if reflect.DeepEqual(final, original) {
		t.Fatalf("expected edits to adjust regions before glue, got unchanged regions %v", final)
	}

	v.undoStack.GlueFrom(mark)

	v.undoStack.Undo(true)
	if got := v.GetRegions(key); !reflect.DeepEqual(got, original) {
		t.Fatalf("expected glued undo to restore regions %v, got %v", original, got)
	}

	v.undoStack.Redo(true)
	if got := v.GetRegions(key); !reflect.DeepEqual(got, final) {
		t.Fatalf("expected glued redo to restore regions %v, got %v", final, got)
	}
}
