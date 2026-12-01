package painter

import (
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/fontscan"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// lazyFaces sets up the font map a bold label gets: the bold font, the regular
// font as its fallback, then the emoji and symbol fonts and the locale's font.
func lazyFaces() *dynamicFontMap {
	return lookupFaces(theme.DefaultTextBoldFont(), theme.DefaultTextFont(),
		[]fyne.Resource{theme.DefaultEmojiFont(), theme.DefaultSymbolFont()}, fontscan.SansSerif, fyne.TextStyle{Bold: true})
}

// fontsOf returns the parsed font behind each face, which stays the same
// however often a face for it is made.
func fontsOf(faces []*font.Face) []*font.Font {
	fonts := make([]*font.Font, len(faces))
	for i, f := range faces {
		fonts[i] = f.Font
	}
	return fonts
}

// TestLookupFaces_TextTheFontHasLoadsNoFallback checks that text the theme's
// font has every glyph of parses no fallback font.
func TestLookupFaces_TextTheFontHasLoadsNoFallback(t *testing.T) {
	faces := lazyFaces()

	for _, r := range "Load 42.5% é" {
		assert.True(t, faces.faces[0] == faces.ResolveFace(r), "rune %q did not come from the theme's font", r)
	}
	assert.Equal(t, 1, len(faces.faces), "a fallback was loaded")
}

// TestLookupFaces_LoadsFallbacksUpToTheOneNeeded checks that a rune only a
// later fallback has loads the fallbacks before it and that one, in order,
// and no more.
func TestLookupFaces_LoadsFallbacksUpToTheOneNeeded(t *testing.T) {
	faces := lazyFaces()

	face := faces.ResolveFace('😀')

	want := []*font.Font{
		loadMeasureFont(theme.DefaultTextBoldFont()).Font,
		loadMeasureFont(theme.DefaultTextFont()).Font,
		loadMeasureFont(theme.DefaultEmojiFont()).Font,
	}
	got := fontsOf(faces.faces)
	if assert.Equal(t, len(want), len(got), "faces loaded") {
		for i := range want {
			assert.True(t, want[i] == got[i], "face %d is not the expected font", i)
		}
	}
	assert.True(t, want[2] == face.Font, "the emoji did not come from the emoji font")
	assert.Equal(t, len(faces.faces), faces.fixed, "a fallback loaded later is not counted as set up with the map")
}

// TestLookupFaces_ResolvesAsWhenLoadedAtOnce checks that each rune resolves to
// the font it did when every fallback was loaded with the map.
func TestLookupFaces_ResolvesAsWhenLoadedAtOnce(t *testing.T) {
	eager := &dynamicFontMap{family: fontscan.SansSerif, faces: []*font.Face{
		loadMeasureFont(theme.DefaultTextBoldFont()),
		loadMeasureFont(theme.DefaultTextFont()),
		loadMeasureFont(theme.DefaultEmojiFont()),
		loadMeasureFont(theme.DefaultSymbolFont()),
	}}
	if local := lookupLangFont(fontscan.SansSerif, font.Aspect{Style: font.StyleNormal, Weight: font.WeightBold}); local != nil {
		eager.addFace(local)
	}
	eager.fixed = len(eager.faces)

	lazy := lazyFaces()
	for _, r := range "Aé€→⌘✓😀" {
		assert.True(t, eager.ResolveFace(r).Font == lazy.ResolveFace(r).Font, "rune %q resolves to another font", r)
	}
}
