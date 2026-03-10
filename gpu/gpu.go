package gpu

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
