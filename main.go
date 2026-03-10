package main

import (
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ignoxx/go-gameboy/cpu"
)

const (
	screenWidth  = 160
	screenHeight = 144
	scale        = 4
)

type Game struct {
	cpu         *cpu.CPU
	screenImage *ebiten.Image
	frameCount  int
}

func NewGame(romPath string) (*Game, error) {
	cpuInstance := cpu.NewCPU()

	data, err := os.ReadFile(romPath)
	if err != nil {
		return nil, err
	}

	cpuInstance.Bus().LoadROM(data)

	screenImage := ebiten.NewImage(screenWidth, screenHeight)

	return &Game{
		cpu:         cpuInstance,
		screenImage: screenImage,
	}, nil
}

func (g *Game) Update() error {
	// Game Boy runs at ~4.2MHz, at 60fps that's ~70k cycles per frame
	// Each instruction takes 1-6 cycles, let's do 50000 steps per frame
	for i := 0; i < 50000; i++ {
		if !g.cpu.IsHalted() {
			g.cpu.Step()
		}
	}
	g.frameCount++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	gpuObj := g.cpu.Bus().GetGPU()

	// Use tile debug view to see raw tiles
	pixels := gpuObj.RenderTileDebug()

	g.screenImage.WritePixels(pixels)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(scale), float64(scale))
	screen.DrawImage(g.screenImage, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth * scale, screenHeight * scale
}

func main() {
	game, err := NewGame("tetris.gb")
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(screenWidth*scale, screenHeight*scale)
	ebiten.SetWindowTitle("Go Game Boy - Tetris")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
