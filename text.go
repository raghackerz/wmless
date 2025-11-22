package main

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var FaceSource *text.GoTextFaceSource

const (
	LargeFontSize = 32
	SmallFontSize = 6
)

func init() {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.PressStart2P_ttf))
	if err != nil {
		log.Fatal(err)
	}
	FaceSource = s
}

const Keys = "ARSTDHNEIOPL"

var GridIdentifiers []string = make([]string, 0, len(Keys)*len(Keys))

func init() {
	for _, key1 := range Keys {
		for _, key2 := range Keys {
			GridIdentifiers = append(GridIdentifiers, string(key1)+string(key2))
		}
	}
}
