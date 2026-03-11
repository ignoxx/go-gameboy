package main_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/ignoxx/go-gameboy/cpu"
)

func TestDebugRender(t *testing.T) {
	cpuInstance := cpu.NewCPU()

	data, err := os.ReadFile("tetris.gb")
	if err != nil {
		t.Fatalf("Failed to read ROM: %v", err)
	}

	cpuInstance.Bus().LoadROM(data)
	cpuInstance.SetInterruptsEnabled(true)

	// Run for a bit
	for i := 0; i < 70000; i++ {
		cpuInstance.StepCycles(4)
	}

	// Now render
	hw := cpuInstance.Bus().GetHardware()
	gpuObj := cpuInstance.Bus().GetGPU()

	lcdc := hw.Read(0xFF40)
	scx := hw.Read(0xFF43)
	scy := hw.Read(0xFF42)

	fmt.Printf("LCDC=0x%02X SCX=0x%02X SCY=0x%02X\n", lcdc, scx, scy)
	fmt.Printf("Will render with BG enabled...\n")

	lcdc |= 0x01 // Force BG on
	pixels := gpuObj.RenderBackground(lcdc, scx, scy)

	fmt.Printf("Rendered %d pixels\n", len(pixels)/4)
}
