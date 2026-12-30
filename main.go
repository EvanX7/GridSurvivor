package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, g.playerX, g.playerY, 20, 20, color.White, true)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480

}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Grid Survivor")
	game := &Game{
		playerX: 320,
		playerY: 240,
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

}
