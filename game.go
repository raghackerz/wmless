package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/go-vgo/robotgo"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Point struct {
	X int
	Y int
}

type Game struct {
	inputRunes            []rune
	currentInput          string
	firstSelection        Point
	isSubGridMode         bool
	hasSelectionBeenFound bool
	mode                  Mode
}

var firstRender = 0

// global GlobalGameState variable
var GlobalGameState = &Game{}

func (g *Game) ResetGame() {
	g.inputRunes = nil
	g.currentInput = ""
	g.firstSelection.X = 0
	g.firstSelection.Y = 0
	g.isSubGridMode = false
	g.mode = DisabledMode
	g.hasSelectionBeenFound = false
}

func (g *Game) Update() error {
	// minimize the window on first render
	// TODO: Think of a better way to do this
	if firstRender < 2 {
		firstRender++
	}
	if firstRender == 2 {
		fmt.Println("Minimizing window on first render")
		ebiten.MinimizeWindow()
		firstRender++
	}

	g.inputRunes = ebiten.AppendInputChars(g.inputRunes[:0])
	if len(g.inputRunes) > 0 {
		for _, r := range g.inputRunes {
			if r >= 'a' && r <= 'z' {
				g.currentInput += string(unicode.ToUpper(r))
			}
		}
	}
	window := mainWindow
	if g.isSubGridMode {
		window = subWindow
	}
	if ebiten.IsKeyPressed(ebiten.KeyEscape) || strings.Contains(g.currentInput, "q") {
		switchMode(DisabledMode)
	}
	found := false
	for i, val := range GridIdentifiers {
		if i >= window.noOfColumns*window.noOfRows {
			break
		}
		if strings.HasPrefix(val, g.currentInput) {
			found = true
		}
		if val == g.currentInput {
			px, py := g.firstSelection.X, g.firstSelection.Y
			x, y := i/window.noOfRows, i%window.noOfRows
			robotgo.Move(px+x*window.gridWidth+window.gridWidth/2, py+y*window.gridHeight+window.gridHeight/2)
			if !g.isSubGridMode {
				g.firstSelection.X = x * mainWindow.gridWidth
				g.firstSelection.Y = y * mainWindow.gridHeight
				g.isSubGridMode = true
				g.currentInput = ""
			} else {
				g.hasSelectionBeenFound = true
			}
		}
	}
	if !found || g.hasSelectionBeenFound {
		switchMode(DisabledMode)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.mode == DisabledMode {
		return
	}

	screen.Fill(BackgroundColor) // Semi-transparent background
	window := mainWindow
	fontSize := LargeFontSize
	dx, dy := 0, 0
	if g.isSubGridMode {
		window = subWindow
		fontSize = SmallFontSize
		dx, dy = g.firstSelection.X, g.firstSelection.Y
	}
	gridImage := window.GetGridImage()
	i := 0
	x, y := dx, dy
	for range window.noOfColumns {
		y = dy
		for range window.noOfRows {
			gm := ebiten.GeoM{}
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(x+window.gridWidth/2-fontSize), float64(y+window.gridHeight/2-fontSize/2))
			if strings.HasPrefix(GridIdentifiers[i], g.currentInput) {
				op.ColorScale.ScaleWithColor(TextColor)
			} else {
				op.ColorScale.ScaleWithColor(DisabledTextColor)
			}
			gm.Translate(float64(x), float64(y))
			screen.DrawImage(gridImage, &ebiten.DrawImageOptions{
				GeoM: gm,
			})
			text.Draw(screen, GridIdentifiers[i], &text.GoTextFace{Source: FaceSource, Size: float64(fontSize)}, op)
			i++
			y += window.gridHeight
		}
		x += window.gridWidth
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func startGame() error {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Wmouseless")
	ebiten.SetWindowFloating(true) // Make window stay on top of other windows
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetWindowDecorated(false)
	ebiten.SetRunnableOnUnfocused(true)
	if err := ebiten.RunGameWithOptions(GlobalGameState, &ebiten.RunGameOptions{ScreenTransparent: true, SkipTaskbar: true}); err != nil {
		return err
	}

	return nil
}
