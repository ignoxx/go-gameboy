package cpu

// Game Boy Hardware Registers
// These are memory-mapped I/O registers at addresses 0xFF00-0xFFFF

type Hardware struct {
	// Joypad (0xFF00)
	joypad uint8

	// Current key states (true = pressed)
	rightPressed  bool
	leftPressed   bool
	upPressed     bool
	downPressed   bool
	aPressed      bool
	bPressed      bool
	selectPressed bool
	startPressed  bool

	// Timer Registers (0xFF04-0xFF07)
	div  uint8 // Divider Register (0xFF04) - increments at 16384Hz
	tima uint8 // Timer Counter (0xFF05)
	tma  uint8 // Timer Modulo (0xFF06)
	tac  uint8 // Timer Control (0xFF07)

	// LCD Registers (0xFF40-0xFF4B)
	lcdc uint8 // LCD Control (0xFF40)
	stat uint8 // LCD Status (0xFF41)
	scy  uint8 // Scroll Y (0xFF42)
	scx  uint8 // Scroll X (0xFF43)
	ly   uint8 // LCD Y Coordinate (0xFF44)
	lyc  uint8 // LY Compare (0xFF45)
	dma  uint8 // DMA Transfer (0xFF46)
	bgp  uint8 // BG Palette (0xFF47)
	obp0 uint8 // OBJ Palette 0 (0xFF48)
	obp1 uint8 // OBJ Palette 1 (0xFF49)
	wy   uint8 // Window Y (0xFF4A)
	wx   uint8 // Window X (0xFF4B)

	// Interrupt Registers
	ie  uint8 // Interrupt Enable (0xFFFF)
	if_ uint8 // Interrupt Flag (0xFF0F)

	// Internal counters
	divCounter  int
	timaCounter int
	lyCounter   int
}

func NewHardware() *Hardware {
	h := &Hardware{
		// Default values - simulate post-boot ROM state
		// These values match what a real Game Boy has after boot
		joypad: 0xCF, // Joypad register default
		div:    0x1E, // Divider register
		tima:   0x00, // Timer counter
		tma:    0x00, // Timer modulo
		tac:    0xF8, // Timer control
		lcdc:   0x91, // LCD on, BG on, window off, sprites off
		stat:   0x85, // LCD status (mode 1, coincidence interrupt)
		scy:    0x00, // Scroll Y
		scx:    0x00, // Scroll X
		ly:     0x00, // LY starts at 0
		lyc:    0x00, // LY compare
		bgp:    0xFC, // BG palette (3, 2, 1, 0)
		obp0:   0xFF, // OBJ palette 0
		obp1:   0xFF, // OBJ palette 1
		wy:     0x00, // Window Y
		wx:     0x00, // Window X
		if_:    0xE1, // Interrupt flags (VBlank, LCD, Timer enabled)
		ie:     0x00, // Interrupt enable
	}
	return h
}

// Update runs every CPU cycle (4.2MHz)
// Returns true if an interrupt should be triggered
func (h *Hardware) Update(cycles int) bool {
	interruptTriggered := false

	// Update DIV register (increments every 256 cycles = 16384Hz)
	h.divCounter += cycles
	for h.divCounter >= 256 {
		h.divCounter -= 256
		h.div++
	}

	// Update TIMA if timer is enabled
	if h.tac&0x04 != 0 { // Timer enabled
		timerFreq := []int{1024, 16, 64, 256}[h.tac&0x03]
		h.timaCounter += cycles
		for h.timaCounter >= timerFreq {
			h.timaCounter -= timerFreq
			h.tima++
			if h.tima == 0 {
				// Timer overflow
				h.tima = h.tma
				h.if_ |= 0x04 // Set timer interrupt flag
				interruptTriggered = true
			}
		}
	}

	return interruptTriggered
}

func (h *Hardware) UpdateJoypad(right, left, up, down, a, b, sel, start bool) {
	h.rightPressed = right
	h.leftPressed = left
	h.upPressed = up
	h.downPressed = down
	h.aPressed = a
	h.bPressed = b
	h.selectPressed = sel
	h.startPressed = start
}

// UpdateLCD updates the LCD state
// Returns true if VBlank interrupt should be triggered
func (h *Hardware) UpdateLCD(cycles int) bool {
	// Check if LCD is enabled (LCDC bit 7)
	if h.lcdc&0x80 == 0 {
		h.ly = 0
		h.lyCounter = 0
		return false
	}

	// Simple LCD emulation - just increment LY
	// Each scanline takes 456 cycles
	h.lyCounter += cycles

	if h.lyCounter >= 456 {
		h.lyCounter -= 456
		h.ly++
		if h.ly > 153 {
			h.ly = 0
		}

		// Check for LY=LYC coincidence
		if h.ly == h.lyc {
			h.stat |= 0x04 // Set coincidence flag
			if h.stat&0x40 != 0 {
				h.if_ |= 0x02 // Set LCD interrupt
				return true
			}
		} else {
			h.stat &^= 0x04 // Clear coincidence flag
		}

		// VBlank starts at line 144
		if h.ly == 144 {
			h.if_ |= 0x01 // Set VBlank interrupt
			return true
		}
	}

	return false
}

func (h *Hardware) Read(address uint16) uint8 {
	switch address {
	case 0xFF00:
		// Joypad register (0xFF00)
		// Bits 7-6: always 1
		// Bits 5-4: selection (0=select, written by game)
		// Bits 3-0: key states (0=pressed, depends on selection)

		// Start with bits 7-6 always set, bits 5-4 = inverse of selection
		value := uint8(0xC0) // bits 7-6 = 1

		// Add the selection bits as written by the game (but inverted for reading)
		// In Game Boy joypad: 0=selected, 1=not selected
		value |= (^h.joypad) & 0x30

		// If direction keys selected (bit 5 = 0 in joypad register)
		if h.joypad&0x20 == 0 {
			if !h.rightPressed {
				value &^= 0x01 // Bit 0 = 0 if right pressed
			}
			if !h.leftPressed {
				value &^= 0x02 // Bit 1 = 0 if left pressed
			}
			if !h.upPressed {
				value &^= 0x04 // Bit 2 = 0 if up pressed
			}
			if !h.downPressed {
				value &^= 0x08 // Bit 3 = 0 if down pressed
			}
		}
		// If button keys selected (bit 4 = 0 in joypad register)
		if h.joypad&0x10 == 0 {
			if !h.aPressed {
				value &^= 0x01 // Bit 0 = 0 if A pressed
			}
			if !h.bPressed {
				value &^= 0x02 // Bit 1 = 0 if B pressed
			}
			if !h.selectPressed {
				value &^= 0x04 // Bit 2 = 0 if Select pressed
			}
			if !h.startPressed {
				value &^= 0x08 // Bit 3 = 0 if Start pressed
			}
		}
		return value
	case 0xFF04:
		return h.div
	case 0xFF05:
		return h.tima
	case 0xFF06:
		return h.tma
	case 0xFF07:
		return h.tac
	case 0xFF40:
		return h.lcdc
	case 0xFF41:
		return h.stat
	case 0xFF42:
		return h.scy
	case 0xFF43:
		return h.scx
	case 0xFF44:
		return h.ly
	case 0xFF45:
		return h.lyc
	case 0xFF46:
		return h.dma
	case 0xFF47:
		return h.bgp
	case 0xFF48:
		return h.obp0
	case 0xFF49:
		return h.obp1
	case 0xFF4A:
		return h.wy
	case 0xFF4B:
		return h.wx
	case 0xFF0F:
		return h.if_
	case 0xFFFF:
		return h.ie
	default:
		return 0xFF
	}
}

func (h *Hardware) Write(address uint16, value uint8) {
	switch address {
	case 0xFF00:
		h.joypad = value
	case 0xFF04:
		h.div = 0 // Writing any value resets DIV to 0
	case 0xFF05:
		h.tima = value
	case 0xFF06:
		h.tma = value
	case 0xFF07:
		h.tac = value
	case 0xFF40:
		if value&0x80 != 0 {
			h.lcdc = value
		} // Ignore attempts to disable LCD
	case 0xFF41:
		h.stat = value
	case 0xFF42:
		h.scy = value
	case 0xFF43:
		h.scx = value
	case 0xFF44:
		// LY is read-only
	case 0xFF45:
		h.lyc = value
	case 0xFF46:
		h.dma = value
		// TODO: Perform DMA transfer
	case 0xFF47:
		h.bgp = value
	case 0xFF48:
		h.obp0 = value
	case 0xFF49:
		h.obp1 = value
	case 0xFF4A:
		h.wy = value
	case 0xFF4B:
		h.wx = value
	case 0xFF0F:
		h.if_ = value
	case 0xFFFF:
		h.ie = value
	}
}

// CheckInterrupts returns the highest priority pending interrupt and clears its flag
func (h *Hardware) CheckInterrupts() (interruptVector uint16, hasInterrupt bool) {
	if h.ie == 0 || h.if_ == 0 {
		return 0, false
	}

	// Check interrupts in priority order: VBlank > LCD > Timer > Serial > Joypad
	if h.ie&0x01 != 0 && h.if_&0x01 != 0 {
		h.if_ &^= 0x01
		return 0x0040, true
	}
	if h.ie&0x02 != 0 && h.if_&0x02 != 0 {
		h.if_ &^= 0x02
		return 0x0048, true
	}
	if h.ie&0x04 != 0 && h.if_&0x04 != 0 {
		h.if_ &^= 0x04
		return 0x0050, true
	}
	if h.ie&0x08 != 0 && h.if_&0x08 != 0 {
		h.if_ &^= 0x08
		return 0x0058, true
	}
	if h.ie&0x10 != 0 && h.if_&0x10 != 0 {
		h.if_ &^= 0x10
		return 0x0060, true
	}

	return 0, false
}
