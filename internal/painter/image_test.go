package painter_test

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/internal/painter/software"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
)

func TestPaintImage_MinSize(t *testing.T) {
	img := canvas.NewImageFromFile("testdata/svg-stroke-default.png")
	img.FillMode = canvas.ImageFillOriginal
	c := test.NewCanvasWithPainter(software.NewPainter())
	c.SetScale(1.0)
	c.SetContent(img)

	// check fallback min
	assert.Equal(t, float32(480), img.MinSize().Width)
	assert.Equal(t, float32(240), img.MinSize().Height)

	// render it with original will set min
	painter.PaintImage(img, c, 100, 100)
	assert.Equal(t, float32(480), img.MinSize().Width)
	assert.Equal(t, float32(240), img.MinSize().Height)
}

func TestPaintImageWithBadSVGElement(t *testing.T) {
	img := canvas.NewImageFromFile("testdata/stroke-bad-element-data.svg")
	c := test.NewCanvasWithPainter(software.NewPainter())
	c.SetContent(img)
	c.Resize(fyne.NewSize(480, 240))
	img.Refresh()

	test.AssertImageMatches(t, "svg-stroke-default.png", c.Capture())
}

func TestPaintImage_SVG(t *testing.T) {
	test.NewTempApp(t)

	for name, tt := range map[string]struct {
		width     float32
		height    float32
		fillMode  canvas.ImageFill
		wantImage string
	}{
		"default": {
			width:  480,
			height: 240,
		},
		"stretchx": {
			width:    640,
			height:   240,
			fillMode: canvas.ImageFillStretch,
		},
		"stretchy": {
			width:    480,
			height:   480,
			fillMode: canvas.ImageFillStretch,
		},
		"containx": {
			width:    640,
			height:   240,
			fillMode: canvas.ImageFillContain,
		},
		"containy": {
			width:    480,
			height:   480,
			fillMode: canvas.ImageFillContain,
		},
	} {
		t.Run(name, func(t *testing.T) {
			img := canvas.NewImageFromFile("testdata/stroke.svg")
			c := test.NewCanvasWithPainter(software.NewPainter())
			c.SetContent(img)
			c.Resize(fyne.NewSize(tt.width, tt.height))
			img.Refresh()
			img.FillMode = tt.fillMode

			test.AssertImageMatches(t, "svg-stroke-"+name+".png", c.Capture())
		})
	}
}

func TestPaintImage_Direct(t *testing.T) {
	img := canvas.NewImageFromFile("testdata/stroke.svg")
	pix := painter.PaintImage(img, nil, 480, 240)

	test.AssertImageMatches(t, "svg-stroke-direct.png", pix)
}

// patterned returns an opaque RGBA picture of the given bounds whose pixels
// differ from their neighbours.
func patterned(r image.Rectangle) *image.RGBA {
	pix := image.NewRGBA(r)
	for i := range pix.Pix {
		pix.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			pix.Pix[i] = 0xff
		}
	}
	return pix
}

// TestPaintImage_PictureNoBiggerThanTarget checks that a picture no bigger
// than where it is drawn is painted as it is, not resampled to its own size:
// the GPU scales it up.
func TestPaintImage_PictureNoBiggerThanTarget(t *testing.T) {
	pix := patterned(image.Rect(0, 0, 4, 3))
	img := canvas.NewImageFromImage(pix)

	assert.Same(t, pix, painter.PaintImage(img, nil, 10, 10))
	assert.Same(t, pix, painter.PaintImage(img, nil, 4, 10), "a picture as wide as its target was copied")
}

// TestPaintImage_PictureBiggerThanTarget checks that a picture larger than
// where it is drawn is still scaled down to that size.
func TestPaintImage_PictureBiggerThanTarget(t *testing.T) {
	img := canvas.NewImageFromImage(patterned(image.Rect(0, 0, 20, 6)))

	assert.Equal(t, image.Rect(0, 0, 10, 6), painter.PaintImage(img, nil, 10, 10).Bounds())
}

// TestPaintImage_PictureNotAtOrigin checks that a picture whose bounds do not
// start at the origin still comes back starting there, with its pixels, as
// painters that place it from the origin need.
func TestPaintImage_PictureNotAtOrigin(t *testing.T) {
	pix := patterned(image.Rect(0, 0, 6, 5)).SubImage(image.Rect(2, 2, 6, 5))
	img := canvas.NewImageFromImage(pix)

	out := painter.PaintImage(img, nil, 10, 10)

	assert.Equal(t, image.Rect(0, 0, 4, 3), out.Bounds())
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			assert.Equal(t, color.RGBAModel.Convert(pix.At(x+2, y+2)), color.RGBAModel.Convert(out.At(x, y)), "pixel %d,%d", x, y)
		}
	}
}
