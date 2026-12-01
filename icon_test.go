package main

import (
	"image/png"
	"os"
	"testing"
)

func TestWriteIcon(t *testing.T) {
	p := os.Getenv("NB_ICON")
	if p == "" {
		t.Skip()
	}
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, makeIcon(256))
}
