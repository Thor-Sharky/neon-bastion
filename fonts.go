package main

import (
	"bytes"
	_ "embed"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Pixel fonts: Silkscreen (titles, labels, numbers) and Pixelify Sans (body text).
// Both are licensed under the SIL Open Font License (see assets/fonts).
var (
	//go:embed assets/fonts/Silkscreen.ttf
	ttfSilk []byte
	//go:embed assets/fonts/PixelifySans-Medium.ttf
	ttfPixMed []byte
	//go:embed assets/fonts/PixelifySans-Bold.ttf
	ttfPixBold []byte

	srcSilk, srcPixMed, srcPixBold *text.GoTextFaceSource
)

func mustFont(b []byte) *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	return s
}

func init() {
	srcSilk = mustFont(ttfSilk)
	srcPixMed = mustFont(ttfPixMed)
	srcPixBold = mustFont(ttfPixBold)
}

type faceKey struct {
	src  *text.GoTextFaceSource
	size int
}

var faceCache = map[faceKey]*text.GoTextFace{}

// pixel fonts look crisp at whole-number sizes
func cachedFace(src *text.GoTextFaceSource, size float64) *text.GoTextFace {
	sz := float64(int(size + 0.5))
	k := faceKey{src, int(sz)}
	if f, ok := faceCache[k]; ok {
		return f
	}
	f := &text.GoTextFace{Source: src, Size: sz}
	// disable ligatures: the pixel fonts' fi/fl ligatures render poorly
	f.SetFeature(text.MustParseTag("liga"), 0)
	f.SetFeature(text.MustParseTag("clig"), 0)
	faceCache[k] = f
	return f
}
