package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
)

// reachableScene is a canvas holding a container with one widget in it, and a
// second widget that was on the canvas and has been taken out of it. Each
// widget has a renderer with one child object.
type reachableScene struct {
	canvas          *dummyCanvas
	root            *fyne.Container
	kept, removed   *dummyWidget
	keptChild       fyne.CanvasObject
	removedChild    fyne.CanvasObject
	destroyedKept   int
	destroyedRemove int
}

func newReachableScene(t *testing.T) *reachableScene {
	t.Helper()
	testClearAll()
	tm := &timeMock{}
	tm.setTime(10, 0)

	s := &reachableScene{canvas: &dummyCanvas{}}
	s.kept = &dummyWidget{onDestroy: func() { s.destroyedKept++ }}
	s.removed = &dummyWidget{onDestroy: func() { s.destroyedRemove++ }}
	s.keptChild = &fyne.Container{}
	s.removedChild = &fyne.Container{}
	Renderer(s.kept).(*dummyWidgetRenderer).objects = []fyne.CanvasObject{s.keptChild}
	Renderer(s.removed).(*dummyWidgetRenderer).objects = []fyne.CanvasObject{s.removedChild}
	s.root = &fyne.Container{Objects: []fyne.CanvasObject{s.kept}}

	for _, obj := range []fyne.CanvasObject{s.root, s.kept, s.keptChild, s.removed, s.removedChild} {
		SetCanvasForObject(obj, s.canvas, nil)
	}

	// The next sweep is due, and no entry has expired.
	lastClean = tm.createTime(9, 30)
	return s
}

func (s *reachableScene) roots() map[fyne.Canvas][]fyne.CanvasObject {
	return map[fyne.Canvas][]fyne.CanvasObject{s.canvas: {s.root}}
}

func registered(obj fyne.CanvasObject) bool {
	_, ok := canvases.Load(obj)
	return ok
}

// TestCleanReachable_DropsRemovedObjects checks that a widget taken out of a
// window, and what its renderer holds, are dropped at the next sweep rather
// than kept until they expire.
func TestCleanReachable_DropsRemovedObjects(t *testing.T) {
	s := newReachableScene(t)

	CleanReachable(true, s.roots)

	assert.False(t, registered(s.removed), "the removed widget is still registered")
	assert.False(t, registered(s.removedChild), "the removed widget's content is still registered")
	assert.False(t, IsRendered(s.removed), "the removed widget still has a renderer")
	assert.Equal(t, 1, s.destroyedRemove, "the removed widget's renderer was not destroyed")
}

// TestCleanReachable_KeepsObjectsInTheWindow checks that what a window still
// holds, including objects reached only through a widget's renderer, keeps its
// registration and renderer.
func TestCleanReachable_KeepsObjectsInTheWindow(t *testing.T) {
	s := newReachableScene(t)

	CleanReachable(true, s.roots)

	assert.True(t, registered(s.root))
	assert.True(t, registered(s.kept))
	assert.True(t, registered(s.keptChild), "an object inside a widget in the window was dropped")
	assert.True(t, IsRendered(s.kept))
	assert.Zero(t, s.destroyedKept)
}

// TestCleanReachable_LeavesOtherCanvases checks that objects on a canvas the
// driver did not list are not touched.
func TestCleanReachable_LeavesOtherCanvases(t *testing.T) {
	s := newReachableScene(t)
	other := &dummyCanvas{}
	elsewhere := &dummyWidget{}
	Renderer(elsewhere)
	SetCanvasForObject(elsewhere, other, nil)

	CleanReachable(true, s.roots)

	assert.True(t, registered(elsewhere), "an object on another canvas was dropped")
	assert.True(t, IsRendered(elsewhere))
}

// TestCleanReachable_KeepsWidgetsNotYetShown checks that a widget built and
// measured but not yet put in a window keeps its renderer: it is on no canvas,
// so being out of every window says nothing about it.
func TestCleanReachable_KeepsWidgetsNotYetShown(t *testing.T) {
	s := newReachableScene(t)
	pending := &dummyWidget{}
	Renderer(pending)

	CleanReachable(true, s.roots)

	assert.True(t, IsRendered(pending), "a widget not yet shown lost its renderer")
}

// TestCleanReachable_MakesNoRenderers checks that looking for what a window
// holds does not create a renderer for a widget that has none.
func TestCleanReachable_MakesNoRenderers(t *testing.T) {
	s := newReachableScene(t)
	unrendered := &dummyWidget{}
	s.root.Objects = append(s.root.Objects, unrendered)

	CleanReachable(true, s.roots)

	assert.False(t, IsRendered(unrendered), "the sweep created a renderer")
}

// TestCleanReachable_OnlyOnCanvasSweeps checks that objects are dropped only
// when the canvas caches are swept, as expired ones are, so a frame that did
// not repaint does not lose them.
func TestCleanReachable_OnlyOnCanvasSweeps(t *testing.T) {
	s := newReachableScene(t)
	asked := false

	CleanReachable(false, func() map[fyne.Canvas][]fyne.CanvasObject {
		asked = true
		return s.roots()
	})

	assert.False(t, asked, "the driver was asked for its roots without a canvas sweep")
	assert.True(t, registered(s.removed))
}

// BenchmarkDestroyUnreachable measures a sweep of a window of 50 rows of 20
// widgets, each with a renderer holding two objects: 3,051 objects in all.
func BenchmarkDestroyUnreachable(b *testing.B) {
	testClearAll()
	c := &dummyCanvas{}
	root := &fyne.Container{}
	SetCanvasForObject(root, c, nil)
	for range 50 {
		row := &fyne.Container{}
		SetCanvasForObject(row, c, nil)
		for range 20 {
			w := &dummyWidget{}
			objs := []fyne.CanvasObject{&fyne.Container{}, &fyne.Container{}}
			Renderer(w).(*dummyWidgetRenderer).objects = objs
			SetCanvasForObject(w, c, nil)
			for _, o := range objs {
				SetCanvasForObject(o, c, nil)
			}
			row.Objects = append(row.Objects, w)
		}
		root.Objects = append(root.Objects, row)
	}
	roots := map[fyne.Canvas][]fyne.CanvasObject{c: {root}}

	b.ReportAllocs()
	for b.Loop() {
		destroyUnreachable(roots)
	}
}
