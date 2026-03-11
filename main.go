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
	// Joypad state (true = pressed)
	right bool
	left  bool
	up    bool
	down  bool
	a     bool
	b     bool
	sel   bool
	start bool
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
	// Update joypad state
	g.right = ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD)
	g.left = ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA)
	g.up = ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW)
	g.down = ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS)
	g.a = ebiten.IsKeyPressed(ebiten.KeyZ) || ebiten.IsKeyPressed(ebiten.KeyX)
	g.b = ebiten.IsKeyPressed(ebiten.KeyC)
	g.sel = ebiten.IsKeyPressed(ebiten.KeyShift)
	g.start = ebiten.IsKeyPressed(ebiten.KeyEnter) || ebiten.IsKeyPressed(ebiten.KeySpace)

	// Update hardware joypad
	hw := g.cpu.Bus().GetHardware()
	hw.UpdateJoypad(g.right, g.left, g.up, g.down, g.a, g.b, g.sel, g.start)

	// Game Boy CPU runs at 4.194304 MHz
	// At 60fps that's 4194304 / 60 = 69888 cycles per frame
	cyclesPerFrame := 69888
	cyclesRun := 0

	for cyclesRun < cyclesPerFrame {
		cycles := g.cpu.StepCycles(4)
		cyclesRun += cycles

		// Check and service interrupts (adds 20 cycles if interrupt occurs)
		if g.cpu.CheckAndServiceInterrupts() {
			cyclesRun += 20
		}
	}

	// Print PC and VRAM status every 60 frames
	if g.frameCount%60 == 0 {
		pc := g.cpu.PC()
		hw := g.cpu.Bus().GetHardware()
		lcdc := hw.Read(0xFF40)
		ly := hw.Read(0xFF44)

		// Check VRAM write stats
		gpuObj := g.cpu.Bus().GetGPU()
		totalWrites, tilesWithData := gpuObj.GetDebugStats()

		log.Printf("Frame %d: PC=0x%04X LCDC=0x%02X LY=%d VRAM writes=%d tiles_with_data=%d",
			g.frameCount, pc, lcdc, ly, totalWrites, tilesWithData)
	}

	g.frameCount++

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	gpuObj := g.cpu.Bus().GetGPU()
	hw := g.cpu.Bus().GetHardware()

	// Get hardware registers for rendering
	lcdc := hw.Read(0xFF40)
	scx := hw.Read(0xFF43)
	scy := hw.Read(0xFF42)
	ly := hw.Read(0xFF44)

	// Debug: Print every 60 frames
	if g.frameCount%60 == 0 {
		pc := g.cpu.PC()
		// Check VRAM write stats
		gpuObj := g.cpu.Bus().GetGPU()
		totalWrites, tilesWithData := gpuObj.GetDebugStats()

		log.Printf("Frame %d: PC=0x%04X LCDC=0x%02X LY=%d SCX=%d SCY=%d VRAM writes=%d tiles=%d",
			g.frameCount, pc, lcdc, ly, scx, scy, totalWrites, tilesWithData)
	}

	var pixels []byte

	// If LCD is off, show debug tile view to see if tiles loaded
	if lcdc&0x80 == 0 {
		pixels = gpuObj.RenderTileDebug()
	} else {
		// Force background on temporarily for debugging (bit 0 of LCDC)
		// Tetris starts with LCDC=0xE0, which has BG disabled
		lcdc |= 0x01

		// Render the background with proper scrolling
		pixels = gpuObj.RenderBackground(lcdc, scx, scy)
	}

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
