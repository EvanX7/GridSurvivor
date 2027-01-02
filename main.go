package main

import (
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 1920
	screenHeight = 1080
	playerSize   = 50
	enemySize    = 20
)

type Game struct {
	background       *ebiten.Image
	playerX          float32
	playerY          float32
	playerImg        *ebiten.Image
	enemies          []Enemy
	enemyImg         *ebiten.Image
	tempsSpawnEnnemi int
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

	g.tempsSpawnEnnemi += 1
	if g.tempsSpawnEnnemi >= 120 {
		min := 0
		max := screenWidth - playerSize

		g.enemies = append(g.enemies, Enemy{
			enemyX: float32(min + rand.IntN((max)-min+1)),
			enemyY: float32(min + rand.IntN((max)-min+1)),
		})

		g.tempsSpawnEnnemi = 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.background, nil)

	opPlayer := &ebiten.DrawImageOptions{}
	w, h := g.playerImg.Bounds().Dx(), g.playerImg.Bounds().Dy()
	opPlayer.GeoM.Scale(float64(playerSize)/float64(w), float64(playerSize)/float64(h))
	opPlayer.GeoM.Translate(float64(g.playerX), float64(g.playerY))

	screen.DrawImage(g.playerImg, opPlayer)

	for i := range g.enemies {
		opEnemy := &ebiten.DrawImageOptions{}
		w, h := g.enemyImg.Bounds().Dx(), g.enemyImg.Bounds().Dy()
		opEnemy.GeoM.Scale(float64(enemySize)/float64(w), float64(enemySize)/float64(h))
		opEnemy.GeoM.Translate(float64(g.enemies[i].enemyX), float64(g.enemies[i].enemyY))
		screen.DrawImage(g.enemyImg, opEnemy)
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight

}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Grid Survivor")
	background, _, err := ebitenutil.NewImageFromFile("assets/background.png")
	if err != nil {
		log.Fatal(err)
	}

	playerImg, _, err := ebitenutil.NewImageFromFile("assets/joueur_face.png")
	if err != nil {
		log.Fatal(err)
	}

	enemyImg, _, err := ebitenutil.NewImageFromFile("assets/enemy_face.png")
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		background: background,
		playerX:    320,
		playerY:    240,
		playerImg:  playerImg,
		enemyImg:   enemyImg,
		enemies: []Enemy{
			{enemyX: 50, enemyY: 50},
		},
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

}
