package gpu

import "fmt"

const (
	SCREEN_WIDTH  = 160
	SCREEN_HEIGHT = 144
	TILE_SIZE     = 8

	TILEMAP_0_BEGIN = 0x9800
	TILEMAP_0_END   = 0x9BFF
	TILEMAP_1_BEGIN = 0x9C00
	TILEMAP_1_END   = 0x9FFF

	TILE_DATA_0_BEGIN = 0x8000
	TILE_DATA_0_END   = 0x8FFF
	TILE_DATA_1_BEGIN = 0x8800
	TILE_DATA_1_END   = 0x9FFF
)

var GameBoyColors = [4]uint32{
	0xFF9BBC0F, // lightest green
	0xFF8BAC0F, // light green
	0xFF306230, // dark green
	0xFF0F380F, // darkest green
}

type GPU struct {
	vram         [VRAM_SIZE]uint8
	tileSet      [NUM_TILES]Tile
	totalWrites  uint32 // Total VRAM writes for debugging
	tilesWritten uint32 // Number of non-empty tiles
}

func NewGPU() *GPU {
	g := &GPU{}
	for i := range NUM_TILES {
		g.tileSet[i] = EmptyTile()
	}
	// Load boot ROM tiles (Nintendo logo and system tiles)
	bootROM := NewBootROM()
	bootROM.LoadTiles(g)
	return g
}

func (g *GPU) preloadDebugTiles() {
	// Create a checkerboard pattern for tile 0 - use pixels 1 and 2
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if (x+y)%2 == 0 {
				g.tileSet[0][y][x] = TilePixelTwo // light color
			} else {
				g.tileSet[0][y][x] = TilePixelOne // medium color
			}
		}
	}

	// Create a filled tile for tile 1 - use pixel value 3
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			g.tileSet[1][y][x] = TilePixelThree // darkest
		}
	}

	// Create a gradient tile for tile 2 - use all 4 values
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			g.tileSet[2][y][x] = TilePixelValue((x + y) % 4)
		}
	}

	// Pre-fill the tilemap (0x9800-0x9BFF) with tile indices 0, 1, 2 to show the tiles
	for i := 0; i < 32*32; i++ {
		tileIndex := (i / 32) % 3 // Cycle through tiles 0, 1, 2
		g.vram[0x1800+uint16(i)] = uint8(tileIndex)
	}

	// Also pre-fill tilemap 1 (0x9C00-0x9FFF)
	for i := 0; i < 32*32; i++ {
		tileIndex := ((i + 1) / 32) % 3 // Offset the pattern
		g.vram[0x1C00+uint16(i)] = uint8(tileIndex)
	}
}

func (g *GPU) ReadVRAM(address uint16) uint8 {
	addr := address - VRAM_BEGIN
	return g.vram[addr]
}

func (g *GPU) WriteVRAM(address uint16, value uint8) {
	addr := address - VRAM_BEGIN
	g.vram[addr] = value
	g.totalWrites++

	// Debug disabled
	_ = addr
	_ = fmt.Sprintf

	if addr >= 0x1800 {
		return
	}

	normalizedIndex := addr & 0xFFFE

	byte1 := g.vram[normalizedIndex]
	byte2 := g.vram[normalizedIndex+1]

	tileIndex := addr / 16
	rowIndex := (addr % 16) / 2

	for pixelIndex := range 8 {
		mask := uint8(1 << (7 - pixelIndex))
		lsb := byte1 & mask
		msb := byte2 & mask

		var value TilePixelValue
		switch {
		case lsb != 0 && msb != 0:
			value = TilePixelThree
		case lsb == 0 && msb != 0:
			value = TilePixelTwo
		case lsb != 0 && msb == 0:
			value = TilePixelOne
		default:
			value = TilePixelZero
		}

		g.tileSet[tileIndex][rowIndex][pixelIndex] = value
	}
}

func (g *GPU) GetTileSet() *[NUM_TILES]Tile {
	return &g.tileSet
}

func (g *GPU) RenderTileDebug() []byte {
	pixels := make([]byte, SCREEN_WIDTH*SCREEN_HEIGHT*4)

	tilesPerRow := SCREEN_WIDTH / TILE_SIZE
	tilesPerCol := SCREEN_HEIGHT / TILE_SIZE

	for ty := 0; ty < tilesPerCol; ty++ {
		for tx := 0; tx < tilesPerRow; tx++ {
			tileIndex := ty*tilesPerRow + tx
			if tileIndex >= NUM_TILES {
				break
			}

			tile := g.tileSet[tileIndex]
			for y := 0; y < TILE_SIZE; y++ {
				for x := 0; x < TILE_SIZE; x++ {
					screenX := tx*TILE_SIZE + x
					screenY := ty*TILE_SIZE + y
					if screenX >= SCREEN_WIDTH || screenY >= SCREEN_HEIGHT {
						continue
					}
					pixelVal := tile[y][x]
					idx := (screenY*SCREEN_WIDTH + screenX) * 4
					color := GameBoyColors[pixelVal]
					pixels[idx] = byte(color >> 24)   // R
					pixels[idx+1] = byte(color >> 16) // G
					pixels[idx+2] = byte(color >> 8)  // B
					pixels[idx+3] = byte(color)       // A
				}
			}
		}
	}
	return pixels
}

func (g *GPU) ReadVRAMByte(address uint16) uint8 {
	if address >= VRAM_BEGIN && address <= VRAM_END {
		return g.vram[address-VRAM_BEGIN]
	}
	return 0
}

func (g *GPU) GetDebugStats() (totalWrites uint32, tilesWithData int) {
	tilesWithData = 0
	for i := 0; i < NUM_TILES; i++ {
		hasData := false
		for y := 0; y < 8 && !hasData; y++ {
			for x := 0; x < 8 && !hasData; x++ {
				if g.tileSet[i][y][x] != TilePixelZero {
					hasData = true
				}
			}
		}
		if hasData {
			tilesWithData++
		}
	}
	return g.totalWrites, tilesWithData
}

func (g *GPU) RenderBackground(lcdc, scx, scy uint8) []byte {
	pixels := make([]byte, SCREEN_WIDTH*SCREEN_HEIGHT*4)

	// If LCD is off, return blank screen
	if lcdc&0x80 == 0 {
		return pixels
	}

	tileMapWidth := 32

	// Determine which tilemap to use (0x9800 or 0x9C00)
	// LCDC bit 3: BG Tile Map Display Select (0=0x9800, 1=0x9C00)
	tileMapStart := uint16(0x9800)
	if lcdc&0x08 != 0 {
		tileMapStart = 0x9C00
	}

	// Determine which tile data to use (0x8000 or 0x8800)
	// LCDC bit 4: BG & Window Tile Data Select (0=0x8800, 1=0x8000)
	// If using 0x8800, tile indices are signed (-128 to 127)
	useSignedTiles := lcdc&0x10 == 0

	for screenY := 0; screenY < SCREEN_HEIGHT; screenY++ {
		for screenX := 0; screenX < SCREEN_WIDTH; screenX++ {
			// Apply scrolling
			bgX := (screenX + int(scx)) % 256
			bgY := (screenY + int(scy)) % 256

			tileX := bgX / TILE_SIZE
			tileY := bgY / TILE_SIZE
			pixelX := bgX % TILE_SIZE
			pixelY := bgY % TILE_SIZE

			tileIndex := tileY*tileMapWidth + tileX

			// Read tile number from tilemap
			tileDataAddress := tileMapStart + uint16(tileIndex)
			tileValue := g.ReadVRAMByte(tileDataAddress)

			// Convert tile value to tile set index
			var actualTileIndex uint16
			if useSignedTiles {
				tileIndexSigned := int8(tileValue)
				actualTileIndex = uint16(int16(tileIndexSigned) + 256)
			} else {
				actualTileIndex = uint16(tileValue)
			}

			// Debug output for first few pixels - DISABLED
			// if debugCount < 5 {
			// 	fmt.Printf("Pixel (%d,%d): tileValue=0x%02X actualTileIndex=%d\n", screenX, screenY, tileValue, actualTileIndex)
			// 	debugCount++
			// }

			tile := g.tileSet[actualTileIndex]
			pixelVal := tile[pixelY][pixelX]

			idx := (screenY*SCREEN_WIDTH + screenX) * 4
			color := GameBoyColors[pixelVal]
			pixels[idx] = byte(color >> 24)
			pixels[idx+1] = byte(color >> 16)
			pixels[idx+2] = byte(color >> 8)
			pixels[idx+3] = byte(color)
		}
	}
	return pixels
}
