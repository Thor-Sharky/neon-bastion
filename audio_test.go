package main

import (
	"bytes"
	"io"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

func TestRecordedAudioDecodes(t *testing.T) {
	names := []string{"music"}
	for _, r := range recorded {
		names = append(names, r.name)
	}
	for _, n := range names {
		b, err := audioFS.ReadFile("assets/audio/" + n + ".mp3")
		if err != nil {
			t.Fatalf("%s missing: %v", n, err)
		}
		st, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s decode: %v", n, err)
		}
		pcm, _ := io.ReadAll(st)
		t.Logf("%-8s %.2fs", n, float64(len(pcm))/4/sampleRate)
	}
}
