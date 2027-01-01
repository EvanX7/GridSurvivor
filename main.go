package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 480
	playerSize   = 20
)

type Game struct {
	playerX float32
	playerY float32
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		g.playerY -= 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) {
		g.playerY += 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.playerX -= 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.playerX += 3
	}

	if g.playerX < 0 {
		g.playerX = 0
	}

	if g.playerY < 0 {
		g.playerY = 0
	}

	if g.playerY > screenHeight-playerSize {
		g.playerY = screenHeight - playerSize
	}
	if g.playerX > screenWidth-playerSize {
		g.playerX = screenWidth - playerSize
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, g.playerX, g.playerY, playerSize, playerSize, color.White, true)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight

}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Grid Survivor")
	game := &Game{
		playerX: 320,
		playerY: 240,
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

}
