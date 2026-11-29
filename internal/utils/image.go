package utils

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func LoadImage(path string) (*ebiten.Image, error) {
	ebitenImg, _, err := ebitenutil.NewImageFromFile(path)
	if err != nil {
		return nil, err
	}
	return ebitenImg, nil
}
