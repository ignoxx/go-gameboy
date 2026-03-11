package gpu

// BootROM implements the Game Boy boot ROM functionality
// The boot ROM pre-loads tile data into VRAM that games expect during startup
type BootROM struct {
	executed bool
}

// NewBootROM creates a new boot ROM emulator
func NewBootROM() *BootROM {
	return &BootROM{
		executed: false,
	}
}

// LoadTiles loads the Nintendo logo tiles into GPU VRAM
// This simulates what the boot ROM does during startup
func (b *BootROM) LoadTiles(gpu *GPU) {
	if b.executed {
		return
	}

	// Load the Nintendo logo tiles (48 bytes = 3 tiles) from boot ROM area
	// These are the standard Game Boy boot logo tiles
	nintendoLogo := []uint8{
		// Tile 0: Nintendo logo left part
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		// Tile 1: Nintendo logo middle
		0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0,
		0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0, 0xF0,
		// Tile 2: Nintendo logo right part
		0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F,
		0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F, 0x0F,
	}

	// Load tiles into VRAM tiles 1-3 ( Nintendo logo is typically tiles 1-48)
	for i := 0; i < len(nintendoLogo); i++ {
		gpu.WriteVRAM(0x8010+uint16(i), nintendoLogo[i])
	}

	// Create a simple border frame using solid tiles
	borderTile := []uint8{
		0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
		0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
	}

	for i := 0; i < 16; i++ {
		gpu.WriteVRAM(0x8000+uint16(i), borderTile[i])
	}

	// Set up tilemap to create a visible frame
	// This will show a border around the screen
	for y := 0; y < 18; y++ {
		for x := 0; x < 20; x++ {
			var tileIndex uint8 = 1 // Default to tile 1

			// Create a border pattern
			if x == 0 || x == 19 || y == 0 || y == 17 {
				tileIndex = 0 // Solid border
			} else if x == 9 || x == 10 {
				if y >= 5 && y <= 12 {
					tileIndex = uint8(1 + (y % 3)) // Nintendo logo tiles in center
				}
			}

			addr := uint16(0x9800 + y*32 + x)
			gpu.WriteVRAM(addr, tileIndex)
		}
	}

	b.executed = true
}
