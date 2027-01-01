package main

import (
	"image/color"
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 480
	playerSize   = 20
)

type Game struct {
	playerX  float32
	playerY  float32
	enemies  []Enemy
	minuteur int
}

type Enemy struct {
	enemyX float32
	enemyY float32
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

	for i := range g.enemies {
		if g.enemies[i].enemyX < g.playerX {
			g.enemies[i].enemyX += 1
		}
		if g.enemies[i].enemyX > g.playerX {
			g.enemies[i].enemyX -= 1
		}
		if g.enemies[i].enemyY < g.playerY {
			g.enemies[i].enemyY += 1
		}
		if g.enemies[i].enemyY > g.playerY {
			g.enemies[i].enemyY -= 1
		}
	}

	g.minuteur += 1
	if g.minuteur >= 240 {
		min := 0
		max := screenWidth - playerSize

		g.enemies = append(g.enemies, Enemy{
			enemyX: float32(min + rand.IntN((max)-min+1)),
			enemyY: float32(min + rand.IntN((max)-min+1)),
		})

		g.minuteur = 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, g.playerX, g.playerY, playerSize, playerSize, color.White, true)
	for i := range g.enemies {
		vector.FillRect(screen, g.enemies[i].enemyX, g.enemies[i].enemyY, playerSize, playerSize, color.RGBA{255, 0, 0, 255}, true)
	}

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
		enemies: []Enemy{
			{enemyX: 50, enemyY: 50},
		},
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

}
