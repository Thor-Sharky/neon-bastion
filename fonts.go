package main

import (
	"bytes"
	_ "embed"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Orbitron and Rajdhani are licensed under the SIL Open Font License (see assets/fonts).
var (
	//go:embed assets/fonts/Orbitron-Bold.ttf
	ttfOrbBold []byte
	//go:embed assets/fonts/Orbitron-Black.ttf
	ttfOrbBlack []byte
	//go:embed assets/fonts/Rajdhani-Medium.ttf
	ttfRajMed []byte
	//go:embed assets/fonts/Rajdhani-SemiBold.ttf
	ttfRajSemi []byte
	//go:embed assets/fonts/Rajdhani-Bold.ttf
	ttfRajBold []byte

	srcOrbBold, srcOrbBlack, srcRajMed, srcRajSemi, srcRajBold *text.GoTextFaceSource
)

func mustFont(b []byte) *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	return s
}

func init() {
	srcOrbBold = mustFont(ttfOrbBold)
	srcOrbBlack = mustFont(ttfOrbBlack)
	srcRajMed = mustFont(ttfRajMed)
	srcRajSemi = mustFont(ttfRajSemi)
	srcRajBold = mustFont(ttfRajBold)
}

type faceKey struct {
	src  *text.GoTextFaceSource
	size int
}

var faceCache = map[faceKey]*text.GoTextFace{}

func cachedFace(src *text.GoTextFaceSource, size float64) *text.GoTextFace {
	k := faceKey{src, int(size * 10)}
	if f, ok := faceCache[k]; ok {
		return f
	}
	f := &text.GoTextFace{Source: src, Size: size}
	faceCache[k] = f
	return f
}
