package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 1919
	screenHeight = 1079
)

type MainWindow struct {
	gridWidth   int
	gridHeight  int
	noOfColumns int
	noOfRows    int
	borderWidth int
	borderColor color.Color
}

var (
	BackgroundColor   = color.RGBA{10, 10, 10, 100}
	BorderColor       = color.RGBA{200, 200, 200, 255}
	TextColor         = color.White
	DisabledTextColor = color.RGBA{10, 10, 10, 150}
)

func (w *MainWindow) GetGridImage() *ebiten.Image {
	gridImage := ebiten.NewImage(w.gridWidth, w.gridHeight)

	horizontalBorderImage := ebiten.NewImage(w.gridWidth, w.borderWidth)
	horizontalBorderImage.Fill(w.borderColor)

	verticalBorderImage := ebiten.NewImage(w.borderWidth, w.gridHeight)
	verticalBorderImage.Fill(w.borderColor)

	// gridImage.DrawImage(horizontalBorderImage, &ebiten.DrawImageOptions{})
	// gridImage.DrawImage(verticalBorderImage, &ebiten.DrawImageOptions{})

	bottomBorderGeoM := ebiten.GeoM{}
	bottomBorderGeoM.Translate(0, float64(w.gridHeight-w.borderWidth))
	gridImage.DrawImage(horizontalBorderImage, &ebiten.DrawImageOptions{
		GeoM: bottomBorderGeoM,
	})

	rightBorderGeoM := ebiten.GeoM{}
	rightBorderGeoM.Translate(float64(w.gridWidth-w.borderWidth), 0)
	gridImage.DrawImage(verticalBorderImage, &ebiten.DrawImageOptions{
		GeoM: rightBorderGeoM,
	})

	return gridImage
}

var mainWindow = &MainWindow{
	gridWidth:   160,
	gridHeight:  120,
	noOfColumns: 12,
	noOfRows:    9,
	borderWidth: 1,
	borderColor: BorderColor,
}

var subWindow = &MainWindow{
	gridWidth:   20,
	gridHeight:  20,
	noOfColumns: 8,
	noOfRows:    6,
	borderWidth: 1,
	borderColor: BorderColor,
}
