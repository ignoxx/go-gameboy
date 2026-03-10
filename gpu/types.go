package gpu

const (
	VRAM_BEGIN = 0x8000
	VRAM_END   = 0x9FFF
	VRAM_SIZE  = VRAM_END - VRAM_BEGIN + 1
)

type TilePixelValue uint8

const (
	TilePixelZero  TilePixelValue = 0
	TilePixelOne   TilePixelValue = 1
	TilePixelTwo   TilePixelValue = 2
	TilePixelThree TilePixelValue = 3
)

type Tile [8][8]TilePixelValue

const NUM_TILES = 384

func EmptyTile() Tile {
	var tile Tile
	for i := range 8 {
		for j := range 8 {
			tile[i][j] = TilePixelZero
		}
	}
	return tile
}
