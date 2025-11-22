package main

import (
	"log"

	"github.com/go-vgo/robotgo"
	"github.com/hajimehoshi/ebiten/v2"
)

type Mode int

const (
	DisabledMode Mode = iota
	NormalMode
	GridMode
)

func closeWindow() {
	ebiten.MinimizeWindow()
	if GlobalGameState.hasSelectionBeenFound {
		robotgo.Click()
	}
	GlobalGameState.ResetGame()
}
func showWindow() {
	if !ebiten.IsWindowMinimized() {
		log.Fatal("Window expected to minimized, but it is not.")
	}
	GlobalGameState.mode = GridMode
	ebiten.RestoreWindow()
}

func switchMode(newMode Mode) {
	switch newMode {
	case DisabledMode:
		closeWindow()
	case GridMode:
		showWindow()
	default:
		closeWindow()
	}
}
