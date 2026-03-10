package gpu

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
	vram    [VRAM_SIZE]uint8
	tileSet [NUM_TILES]Tile
}

func NewGPU() *GPU {
	g := &GPU{}
	for i := range NUM_TILES {
		g.tileSet[i] = EmptyTile()
	}
	return g
}

func (g *GPU) ReadVRAM(address uint16) uint8 {
	addr := address - VRAM_BEGIN
	return g.vram[addr]
}

func (g *GPU) WriteVRAM(address uint16, value uint8) {
	addr := address - VRAM_BEGIN
	g.vram[addr] = value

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

func (g *GPU) RenderBackground() []byte {
	pixels := make([]byte, SCREEN_WIDTH*SCREEN_HEIGHT*4)

	tileMapWidth := 32

	for screenY := 0; screenY < SCREEN_HEIGHT; screenY++ {
		for screenX := 0; screenX < SCREEN_WIDTH; screenX++ {
			tileX := screenX / TILE_SIZE
			tileY := screenY / TILE_SIZE
			pixelX := screenX % TILE_SIZE
			pixelY := screenY % TILE_SIZE

			tileIndex := tileY*tileMapWidth + tileX

			tileDataAddress := VRAM_BEGIN + uint16(tileIndex)
			tileValue := g.ReadVRAMByte(tileDataAddress)

			tileIndexSigned := int8(tileValue)
			actualTileIndex := uint8(tileIndexSigned) + 128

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
