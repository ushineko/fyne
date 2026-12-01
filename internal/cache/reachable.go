package cache

import "fyne.io/fyne/v2"

// destroyUnreachable drops the objects registered on one of the canvases in
// roots that no object in roots leads to any more. A widget taken out of a
// window stays registered until its entry expires, a minute after it was last
// drawn, and keeps everything it holds alive until then.
//
// Objects are followed through containers and through the renderers already
// cached, hidden objects included, so a hidden widget still in a window keeps
// its renderer for the usual minute, and no renderer is made by looking.
// Objects registered on canvases not in roots are left alone.
func destroyUnreachable(roots map[fyne.Canvas][]fyne.CanvasObject) {
	if len(roots) == 0 {
		return
	}

	reached := make(map[fyne.CanvasObject]struct{})
	var visit func(fyne.CanvasObject)
	visit = func(obj fyne.CanvasObject) {
		if obj == nil {
			return
		}
		if _, ok := reached[obj]; ok {
			return
		}
		reached[obj] = struct{}{}

		switch o := obj.(type) {
		case *fyne.Container:
			for _, child := range o.Objects {
				visit(child)
			}
		case fyne.Widget:
			if rinfo := peekRendererInfo(o); rinfo != nil {
				for _, child := range rinfo.renderer.Objects() {
					visit(child)
				}
			}
		}
	}
	for _, objs := range roots {
		for _, obj := range objs {
			visit(obj)
		}
	}

	canvases.Range(func(obj fyne.CanvasObject, cinfo *canvasInfo) bool {
		if _, walked := roots[cinfo.canvas]; !walked {
			return true
		}
		if _, ok := reached[obj]; !ok {
			dropObject(obj, cinfo)
		}
		return true
	})
}
