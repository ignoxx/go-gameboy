package cpu

import "github.com/ignoxx/go-gameboy/gpu"

const MemorySize = 64 * 1024

const (
	VRAM_BEGIN = 0x8000
	VRAM_END   = 0x9FFF
)

type MemoryBus struct {
	memory   [MemorySize]uint8
	gpu      *gpu.GPU
	hardware *Hardware
}

func NewMemoryBus() *MemoryBus {
	return &MemoryBus{
		gpu:      gpu.NewGPU(),
		hardware: NewHardware(),
	}
}

func (mb *MemoryBus) ReadByte(address uint16) uint8 {
	if address >= VRAM_BEGIN && address <= VRAM_END {
		return mb.gpu.ReadVRAM(address)
	}
	// OAM (Object Attribute Memory) at 0xFE00-0xFE9F
	if address >= 0xFE00 && address < 0xFEA0 {
		return mb.memory[address]
	}
	// Unusable memory at 0xFEA0-0xFEFF
	if address >= 0xFEA0 && address < 0xFF00 {
		return 0xFF
	}
	// Hardware registers are at 0xFF00-0xFF7F and 0xFFFF
	if (address >= 0xFF00 && address <= 0xFF7F) || address == 0xFFFF {
		return mb.hardware.Read(address)
	}
	return mb.memory[address]
}

func (mb *MemoryBus) WriteByte(address uint16, value uint8) {
	if address >= VRAM_BEGIN && address <= VRAM_END {
		mb.gpu.WriteVRAM(address, value)
		return
	}
	// OAM (Object Attribute Memory) at 0xFE00-0xFE9F
	if address >= 0xFE00 && address < 0xFEA0 {
		mb.memory[address] = value
		return
	}
	// Unusable memory at 0xFEA0-0xFEFF - writes are ignored
	if address >= 0xFEA0 && address < 0xFF00 {
		return
	}
	// Hardware registers
	if (address >= 0xFF00 && address <= 0xFF7F) || address == 0xFFFF {
		mb.hardware.Write(address, value)
		// Handle DMA transfer
		if address == 0xFF46 {
			mb.doDMATransfer(value)
		}
		return
	}
	mb.memory[address] = value
}

// doDMATransfer performs a DMA transfer from source address to OAM
// DMA transfers 160 bytes from (value << 8) to OAM (0xFE00-0xFE9F)
func (mb *MemoryBus) doDMATransfer(value uint8) {
	source := uint16(value) << 8 // Source address is value * 0x100
	for i := uint16(0); i < 0xA0; i++ {
		mb.memory[0xFE00+i] = mb.ReadByte(source + i)
	}
}

func (mb *MemoryBus) LoadROM(data []byte) {
	copy(mb.memory[:], data)
}

func (mb *MemoryBus) GetGPU() *gpu.GPU {
	return mb.gpu
}

func (mb *MemoryBus) GetHardware() *Hardware {
	return mb.hardware
}

type CPU struct {
	register          Register
	pc                uint16
	sp                uint16
	bus               *MemoryBus
	isHalted          bool
	interruptsEnabled bool // IME - Interrupt Master Enable
}

func (c *CPU) Bus() *MemoryBus {
	return c.bus
}

func (c *CPU) IsHalted() bool {
	return c.isHalted
}

func NewCPU() *CPU {
	cpu := &CPU{
		bus:               NewMemoryBus(),
		pc:                0x0100, // Game Boy ROM entry point
		sp:                0xFFFE, // Initial stack pointer
		interruptsEnabled: false,  // Interrupts start disabled
	}
	// Initialize registers to post-boot values (DMG mode)
	// These are the values after the boot ROM runs
	cpu.register.a = 0x01
	cpu.register.f = FlagRegister{zero: true, subtract: false, halfCarry: true, carry: true} // 0xB0
	cpu.register.b = 0x00
	cpu.register.c = 0x00
	cpu.register.d = 0xFF
	cpu.register.e = 0x56
	cpu.register.h = 0x00
	cpu.register.l = 0x0D
	return cpu
}

func (c *CPU) PC() uint16 {
	return c.pc
}

func (c *CPU) SP() uint16 {
	return c.sp
}

func (c *CPU) RegisterA() uint8 {
	return c.register.a
}

func (c *CPU) RegisterBC() uint16 {
	return c.register.getBC()
}

// Step executes one instruction and returns cycles consumed
func (c *CPU) Step() int {
	// Check for interrupts first
	if c.interruptsEnabled {
		if vector, ok := c.bus.hardware.CheckInterrupts(); ok {
			c.interruptsEnabled = false
			c.push(c.pc)
			c.pc = vector
			return 5 // Interrupt takes 5 cycles
		}
	}

	instructionByte := c.bus.ReadByte(c.pc)

	var i Instruction
	if instructionByte == 0xCB {
		cbByte := c.bus.ReadByte(c.pc + 1)
		i = InstructionFromByteCB(cbByte)
	} else {
		i = InstructionFromByte(instructionByte)
	}

	// Execute and get actual cycle count
	cycles := c.Execute(i)

	return cycles
}

// getInstructionCycles returns the cycle count for an instruction
func (c *CPU) getInstructionCycles(i Instruction) int {
	// Default cycle counts based on instruction type
	switch i.Type {
	case InstNOP:
		return 1
	case InstHALT:
		return 1
	case InstDI, InstEI:
		return 1
	case InstJP:
		if i.Jump == JumpAlways {
			return 4
		}
		return 4 // Conditional takes 4 when taken, 3 when not - we'll use 4 for simplicity
	case InstJR:
		return 3 // JR takes 3 cycles when jumping, 2 when not
	case InstCALL:
		return 6 // CALL takes 6 cycles
	case InstRET:
		return 4 // RET takes 4 cycles
	case InstPUSH:
		return 4 // PUSH takes 4 cycles
	case InstPOP:
		return 3 // POP takes 3 cycles
	case InstLD:
		switch i.LoadType {
		case LoadWord:
			return 3 // LD rr,nn takes 3
		case LoadAFromIndirect:
			return 2 // LD A,(rr) takes 2
		case LoadIndirectFromA:
			return 2 // LD (rr),A takes 2
		case LoadAFromByteAddress:
			return 3 // LDH A,(n) takes 3
		case LoadByteAddressFromA:
			return 3 // LDH (n),A takes 3
		default:
			return 1
		}
	case InstInc, InstDec:
		// 16-bit INC/DEC take 2 cycles
		if i.Target == TargetBC || i.Target == TargetDE || i.Target == TargetHL || i.Target == TargetHLI {
			return 2
		}
		if i.Target == TargetHL {
			return 3 // INC/DEC (HL) takes 3
		}
		return 1 // Register INC/DEC takes 1
	case InstAdd, InstSub, InstAnd, InstOr, InstXor:
		if i.Target == TargetHL {
			return 2 // Operations on (HL) take 2
		}
		return 1 // Register operations take 1
	case InstCp:
		if i.Target == TargetD8 {
			return 2 // CP d8 takes 2 cycles
		}
		if i.Target == TargetHL {
			return 2 // CP (HL) takes 2 cycles
		}
		return 1 // CP r takes 1 cycle
	default:
		return 1
	}
}

// StepCycles runs the CPU for a specific number of cycles
// Returns actual cycles consumed
func (c *CPU) StepCycles(minCycles int) int {
	// Execute one instruction and get actual cycles
	cycles := c.Step()

	// Update hardware timers
	c.bus.hardware.Update(cycles)

	// Update LCD
	c.bus.hardware.UpdateLCD(cycles)

	return cycles
}

func (c *CPU) Execute(instruction Instruction) int {
	cycles := 0
	switch instruction.Type {
	case InstAdd:
		cycles = c.executeAdd(instruction)
	case InstAddHL:
		cycles = c.executeAddHL(instruction)
	case InstAdc:
		cycles = c.executeAdc(instruction)
	case InstSub:
		cycles = c.executeSub(instruction)
	case InstSbc:
		cycles = c.executeSbc(instruction)
	case InstAnd:
		cycles = c.executeAnd(instruction)
	case InstOr:
		cycles = c.executeOr(instruction)
	case InstXor:
		cycles = c.executeXor(instruction)
	case InstCp:
		cycles = c.executeCp(instruction)
	case InstInc:
		cycles = c.executeInc(instruction)
	case InstDec:
		cycles = c.executeDec(instruction)
	case InstCcf:
		cycles = c.executeCcf()
	case InstScf:
		cycles = c.executeScf()
	case InstRra:
		cycles = c.executeRra()
	case InstRla:
		cycles = c.executeRla()
	case InstRrca:
		cycles = c.executeRrca()
	case InstRrla:
		cycles = c.executeRrla()
	case InstCpl:
		cycles = c.executeCpl()
	case InstBit:
		cycles = c.executeBit(instruction)
	case InstSet:
		cycles = c.executeSet(instruction)
	case InstRes:
		cycles = c.executeRes(instruction)
	case InstSrl:
		cycles = c.executeSrl(instruction)
	case InstRr:
		cycles = c.executeRr(instruction)
	case InstRl:
		cycles = c.executeRl(instruction)
	case InstRrc:
		cycles = c.executeRrc(instruction)
	case InstRlc:
		cycles = c.executeRlc(instruction)
	case InstSra:
		cycles = c.executeSra(instruction)
	case InstSla:
		cycles = c.executeSla(instruction)
	case InstSwap:
		cycles = c.executeSwap(instruction)
	case InstJP:
		cycles = c.executeJP(instruction)
	case InstJR:
		cycles = c.executeJR(instruction)
	case InstJPI:
		cycles = c.executeJPI()
	case InstLD:
		cycles = c.executeLD(instruction)
	case InstPUSH:
		cycles = c.executePUSH(instruction)
	case InstPOP:
		cycles = c.executePOP(instruction)
	case InstCALL:
		cycles = c.executeCALL(instruction)
	case InstRET:
		cycles = c.executeRET(instruction)
	case InstNOP:
		cycles = c.executeNOP()
	case InstHALT:
		cycles = c.executeHALT()
	case InstDI:
		cycles = c.executeDI()
	case InstEI:
		cycles = c.executeEI()
	default:
		// Unknown instruction - just skip it
		cycles = 1
	}

	if instruction.Type != InstJP && instruction.Type != InstJPI &&
		instruction.Type != InstJR && instruction.Type != InstCALL &&
		instruction.Type != InstRET {
		c.pc += instruction.Length
	}

	return cycles
}

func (c *CPU) executeSbc(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.sbc(c.register.a)
	case TargetB:
		c.register.a = c.sbc(c.register.b)
	case TargetC:
		c.register.a = c.sbc(c.register.c)
	case TargetD:
		c.register.a = c.sbc(c.register.d)
	case TargetE:
		c.register.a = c.sbc(c.register.e)
	case TargetH:
		c.register.a = c.sbc(c.register.h)
	case TargetL:
		c.register.a = c.sbc(c.register.l)
	case TargetHL:
		c.register.a = c.sbc(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.sbc(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeSub(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.sub(c.register.a)
	case TargetB:
		c.register.a = c.sub(c.register.b)
	case TargetC:
		c.register.a = c.sub(c.register.c)
	case TargetD:
		c.register.a = c.sub(c.register.d)
	case TargetE:
		c.register.a = c.sub(c.register.e)
	case TargetH:
		c.register.a = c.sub(c.register.h)
	case TargetL:
		c.register.a = c.sub(c.register.l)
	case TargetHL:
		c.register.a = c.sub(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.sub(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeAdc(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.adc(c.register.a)
	case TargetB:
		c.register.a = c.adc(c.register.b)
	case TargetC:
		c.register.a = c.adc(c.register.c)
	case TargetD:
		c.register.a = c.adc(c.register.d)
	case TargetE:
		c.register.a = c.adc(c.register.e)
	case TargetH:
		c.register.a = c.adc(c.register.h)
	case TargetL:
		c.register.a = c.adc(c.register.l)
	case TargetHL:
		c.register.a = c.adc(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.adc(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeAddHL(instruction Instruction) int {
	switch instruction.Target {
	case TargetBC:
		c.register.setHL(c.addHL(c.register.getBC()))
	case TargetDE:
		c.register.setHL(c.addHL(c.register.getDE()))
	case TargetHL:
		c.register.setHL(c.addHL(c.register.getHL()))
	default:
		panic("Unknown target")

	}
	return 2
}

func (c *CPU) executeAdd(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.add(c.register.a)
	case TargetB:
		c.register.a = c.add(c.register.b)
	case TargetC:
		c.register.a = c.add(c.register.c)
	case TargetD:
		c.register.a = c.add(c.register.d)
	case TargetE:
		c.register.a = c.add(c.register.e)
	case TargetH:
		c.register.a = c.add(c.register.h)
	case TargetL:
		c.register.a = c.add(c.register.l)
	case TargetHL:
		c.register.a = c.add(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.add(c.readNextByte())
	default:
		panic("Unknown target")

	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) sbc(value uint8) uint8 {
	carry := uint8(0)
	if c.register.f.carry {
		carry = 1
	}

	a := c.register.a
	result := uint16(a) - uint16(value) - uint16(carry)
	newValue := uint8(result)

	c.register.f.zero = newValue == 0
	c.register.f.subtract = true
	c.register.f.carry = uint16(a) < uint16(value)+uint16(carry)
	c.register.f.halfCarry = (a & 0xF) < ((value & 0xF) + carry)

	return newValue
}

func (c *CPU) sub(value uint8) uint8 {
	diff := uint16(c.register.a) - uint16(value)
	newValue := uint8(diff)

	c.register.f.zero = newValue == 0
	c.register.f.subtract = true
	c.register.f.carry = diff > 0xFF
	c.register.f.halfCarry = (c.register.a&0xF)-(value&0xF) < 0

	return newValue
}

func (c *CPU) adc(value uint8) uint8 {
	carry := uint8(0)
	if c.register.f.carry {
		carry = 1
	}

	sum := uint16(c.register.a) + uint16(value) + uint16(carry)
	newValue := uint8(sum)

	c.register.f.zero = newValue == 0
	c.register.f.subtract = false
	c.register.f.carry = sum > 0xFF
	c.register.f.halfCarry = (c.register.a&0xF)+(value&0xF)+carry > 0xF

	return newValue
}

func (c *CPU) addHL(value uint16) uint16 {
	sum := uint32(c.register.getHL()) + uint32(value)
	newValue := uint16(sum)
	didOverflow := sum > 0xFFFF

	// TODO: we might not need to set the zero flag, test it.
	c.register.f.zero = newValue == 0
	c.register.f.subtract = false
	c.register.f.carry = didOverflow
	c.register.f.halfCarry = (c.register.getHL()&0xFFF)+(value&0xFFF) > 0xFFF

	return newValue
}

func (c *CPU) add(value uint8) uint8 {
	sum := uint16(c.register.a) + uint16(value)
	newValue := uint8(sum)
	didOverflow := sum > 0xFF

	c.register.f.zero = newValue == 0
	c.register.f.subtract = false
	c.register.f.carry = didOverflow

	// Half Carry is set if adding the lower nibbles of the value and register A
	// together result in a value bigger than 0xF. If the result is larger than 0xF
	// than the addition caused a carry from the lower nibble to the upper nibble.
	c.register.f.halfCarry = (c.register.a&0xF)+(value&0xF) > 0xF

	return newValue
}

func (c *CPU) executeAnd(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.and(c.register.a)
	case TargetB:
		c.register.a = c.and(c.register.b)
	case TargetC:
		c.register.a = c.and(c.register.c)
	case TargetD:
		c.register.a = c.and(c.register.d)
	case TargetE:
		c.register.a = c.and(c.register.e)
	case TargetH:
		c.register.a = c.and(c.register.h)
	case TargetL:
		c.register.a = c.and(c.register.l)
	case TargetHL:
		c.register.a = c.and(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.and(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeOr(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.or(c.register.a)
	case TargetB:
		c.register.a = c.or(c.register.b)
	case TargetC:
		c.register.a = c.or(c.register.c)
	case TargetD:
		c.register.a = c.or(c.register.d)
	case TargetE:
		c.register.a = c.or(c.register.e)
	case TargetH:
		c.register.a = c.or(c.register.h)
	case TargetL:
		c.register.a = c.or(c.register.l)
	case TargetHL:
		c.register.a = c.or(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.or(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeXor(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.xor(c.register.a)
	case TargetB:
		c.register.a = c.xor(c.register.b)
	case TargetC:
		c.register.a = c.xor(c.register.c)
	case TargetD:
		c.register.a = c.xor(c.register.d)
	case TargetE:
		c.register.a = c.xor(c.register.e)
	case TargetH:
		c.register.a = c.xor(c.register.h)
	case TargetL:
		c.register.a = c.xor(c.register.l)
	case TargetHL:
		c.register.a = c.xor(c.bus.ReadByte(c.register.getHL()))
	case TargetD8:
		c.register.a = c.xor(c.readNextByte())
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeCp(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.cp(c.register.a)
	case TargetB:
		c.cp(c.register.b)
	case TargetC:
		c.cp(c.register.c)
	case TargetD:
		c.cp(c.register.d)
	case TargetE:
		c.cp(c.register.e)
	case TargetH:
		c.cp(c.register.h)
	case TargetL:
		c.cp(c.register.l)
	case TargetD8:
		c.cp(c.readNextByte())
	case TargetHL:
		c.cp(c.bus.ReadByte(c.register.getHL()))
	default:
		panic("Unknown target")
	}
	// Calculate cycles based on target
	cycles := 1
	if instruction.Target == TargetHL || instruction.Target == TargetD8 {
		cycles = 2
	}
	return cycles
}

func (c *CPU) executeInc(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.inc(c.register.a)
		return 1
	case TargetB:
		c.register.b = c.inc(c.register.b)
		return 1
	case TargetC:
		c.register.c = c.inc(c.register.c)
		return 1
	case TargetD:
		c.register.d = c.inc(c.register.d)
		return 1
	case TargetE:
		c.register.e = c.inc(c.register.e)
		return 1
	case TargetH:
		c.register.h = c.inc(c.register.h)
		return 1
	case TargetL:
		c.register.l = c.inc(c.register.l)
		return 1
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.inc(c.bus.ReadByte(hl)))
		return 3
	// 16-bit increment
	case TargetBC:
		c.register.setBC(c.register.getBC() + 1)
		return 2
	case TargetDE:
		c.register.setDE(c.register.getDE() + 1)
		return 2
	case TargetHLI:
		c.register.setHL(c.register.getHL() + 1)
		return 2
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeDec(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.dec(c.register.a)
		return 1
	case TargetB:
		c.register.b = c.dec(c.register.b)
		return 1
	case TargetC:
		c.register.c = c.dec(c.register.c)
		return 1
	case TargetD:
		c.register.d = c.dec(c.register.d)
		return 1
	case TargetE:
		c.register.e = c.dec(c.register.e)
		return 1
	case TargetH:
		c.register.h = c.dec(c.register.h)
		return 1
	case TargetL:
		c.register.l = c.dec(c.register.l)
		return 1
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.dec(c.bus.ReadByte(hl)))
		return 3
	// 16-bit decrement
	case TargetBC:
		c.register.setBC(c.register.getBC() - 1)
		return 2
	case TargetDE:
		c.register.setDE(c.register.getDE() - 1)
		return 2
	case TargetHLI:
		c.sp-- // DEC SP
		return 2
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeCcf() int {
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = !c.register.f.carry
	return 1
}

func (c *CPU) executeScf() int {
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = true
	return 1
}

func (c *CPU) executeRra() int {
	oldCarry := c.register.f.carry
	c.register.f.carry = (c.register.a & 0x01) != 0
	c.register.a = (c.register.a >> 1)
	if oldCarry {
		c.register.a |= 0x80
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return 1
}

func (c *CPU) executeRla() int {
	oldCarry := c.register.f.carry
	c.register.f.carry = (c.register.a & 0x80) != 0
	c.register.a = (c.register.a << 1)
	if oldCarry {
		c.register.a |= 0x01
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return 1
}

func (c *CPU) executeRrca() int {
	c.register.f.carry = (c.register.a & 0x01) != 0
	c.register.a = (c.register.a >> 1)
	if c.register.f.carry {
		c.register.a |= 0x80
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return 1
}

func (c *CPU) executeRrla() int {
	c.register.f.carry = (c.register.a & 0x80) != 0
	c.register.a = (c.register.a << 1)
	if c.register.f.carry {
		c.register.a |= 0x01
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return 1
}

func (c *CPU) executeCpl() int {
	c.register.a = ^c.register.a
	c.register.f.subtract = true
	c.register.f.halfCarry = true
	return 1
}

func (c *CPU) executeBit(instruction Instruction) int {
	bit := instruction.Bit
	var value uint8
	switch instruction.Target {
	case TargetA:
		value = c.register.a
	case TargetB:
		value = c.register.b
	case TargetC:
		value = c.register.c
	case TargetD:
		value = c.register.d
	case TargetE:
		value = c.register.e
	case TargetH:
		value = c.register.h
	case TargetL:
		value = c.register.l
	case TargetHL:
		value = c.bus.ReadByte(c.register.getHL())
	default:
		panic("Unknown target")
	}
	c.register.f.zero = (value & (1 << bit)) == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = true
	return 2
}

func (c *CPU) executeSet(instruction Instruction) int {
	bit := instruction.Bit
	switch instruction.Target {
	case TargetA:
		c.register.a |= (1 << bit)
	case TargetB:
		c.register.b |= (1 << bit)
	case TargetC:
		c.register.c |= (1 << bit)
	case TargetD:
		c.register.d |= (1 << bit)
	case TargetE:
		c.register.e |= (1 << bit)
	case TargetH:
		c.register.h |= (1 << bit)
	case TargetL:
		c.register.l |= (1 << bit)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.bus.ReadByte(hl)|(1<<bit))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeRes(instruction Instruction) int {
	bit := instruction.Bit
	switch instruction.Target {
	case TargetA:
		c.register.a &= ^(1 << bit)
	case TargetB:
		c.register.b &= ^(1 << bit)
	case TargetC:
		c.register.c &= ^(1 << bit)
	case TargetD:
		c.register.d &= ^(1 << bit)
	case TargetE:
		c.register.e &= ^(1 << bit)
	case TargetH:
		c.register.h &= ^(1 << bit)
	case TargetL:
		c.register.l &= ^(1 << bit)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.bus.ReadByte(hl)&^(1<<bit))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeSrl(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.srl(c.register.a)
	case TargetB:
		c.register.b = c.srl(c.register.b)
	case TargetC:
		c.register.c = c.srl(c.register.c)
	case TargetD:
		c.register.d = c.srl(c.register.d)
	case TargetE:
		c.register.e = c.srl(c.register.e)
	case TargetH:
		c.register.h = c.srl(c.register.h)
	case TargetL:
		c.register.l = c.srl(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.srl(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeRrc(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.rrc(c.register.a)
	case TargetB:
		c.register.b = c.rrc(c.register.b)
	case TargetC:
		c.register.c = c.rrc(c.register.c)
	case TargetD:
		c.register.d = c.rrc(c.register.d)
	case TargetE:
		c.register.e = c.rrc(c.register.e)
	case TargetH:
		c.register.h = c.rrc(c.register.h)
	case TargetL:
		c.register.l = c.rrc(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.rrc(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeRlc(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.rlc(c.register.a)
	case TargetB:
		c.register.b = c.rlc(c.register.b)
	case TargetC:
		c.register.c = c.rlc(c.register.c)
	case TargetD:
		c.register.d = c.rlc(c.register.d)
	case TargetE:
		c.register.e = c.rlc(c.register.e)
	case TargetH:
		c.register.h = c.rlc(c.register.h)
	case TargetL:
		c.register.l = c.rlc(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.rlc(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeRr(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.rr(c.register.a)
	case TargetB:
		c.register.b = c.rr(c.register.b)
	case TargetC:
		c.register.c = c.rr(c.register.c)
	case TargetD:
		c.register.d = c.rr(c.register.d)
	case TargetE:
		c.register.e = c.rr(c.register.e)
	case TargetH:
		c.register.h = c.rr(c.register.h)
	case TargetL:
		c.register.l = c.rr(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.rr(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeRl(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.rl(c.register.a)
	case TargetB:
		c.register.b = c.rl(c.register.b)
	case TargetC:
		c.register.c = c.rl(c.register.c)
	case TargetD:
		c.register.d = c.rl(c.register.d)
	case TargetE:
		c.register.e = c.rl(c.register.e)
	case TargetH:
		c.register.h = c.rl(c.register.h)
	case TargetL:
		c.register.l = c.rl(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.rl(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeSra(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.sra(c.register.a)
	case TargetB:
		c.register.b = c.sra(c.register.b)
	case TargetC:
		c.register.c = c.sra(c.register.c)
	case TargetD:
		c.register.d = c.sra(c.register.d)
	case TargetE:
		c.register.e = c.sra(c.register.e)
	case TargetH:
		c.register.h = c.sra(c.register.h)
	case TargetL:
		c.register.l = c.sra(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.sra(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeSla(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.sla(c.register.a)
	case TargetB:
		c.register.b = c.sla(c.register.b)
	case TargetC:
		c.register.c = c.sla(c.register.c)
	case TargetD:
		c.register.d = c.sla(c.register.d)
	case TargetE:
		c.register.e = c.sla(c.register.e)
	case TargetH:
		c.register.h = c.sla(c.register.h)
	case TargetL:
		c.register.l = c.sla(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.sla(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) executeSwap(instruction Instruction) int {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.swap(c.register.a)
	case TargetB:
		c.register.b = c.swap(c.register.b)
	case TargetC:
		c.register.c = c.swap(c.register.c)
	case TargetD:
		c.register.d = c.swap(c.register.d)
	case TargetE:
		c.register.e = c.swap(c.register.e)
	case TargetH:
		c.register.h = c.swap(c.register.h)
	case TargetL:
		c.register.l = c.swap(c.register.l)
	case TargetHL:
		hl := c.register.getHL()
		c.bus.WriteByte(hl, c.swap(c.bus.ReadByte(hl)))
	default:
		panic("Unknown target")
	}
	return 2
}

func (c *CPU) and(value uint8) uint8 {
	result := c.register.a & value
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = true
	c.register.f.carry = false
	return result
}

func (c *CPU) or(value uint8) uint8 {
	result := c.register.a | value
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = false
	return result
}

func (c *CPU) xor(value uint8) uint8 {
	result := c.register.a ^ value
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = false
	return result
}

func (c *CPU) cp(value uint8) {
	diff := uint16(c.register.a) - uint16(value)
	newValue := uint8(diff)
	c.register.f.zero = newValue == 0
	c.register.f.subtract = true
	c.register.f.carry = diff > 0xFF
	c.register.f.halfCarry = (c.register.a&0xF)-(value&0xF) < 0
}

func (c *CPU) inc(value uint8) uint8 {
	result := value + 1
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = (value & 0xF) == 0xF
	return result
}

func (c *CPU) dec(value uint8) uint8 {
	result := value - 1
	c.register.f.zero = result == 0
	c.register.f.subtract = true
	c.register.f.halfCarry = (value & 0xF) == 0
	return result
}

func (c *CPU) srl(value uint8) uint8 {
	c.register.f.carry = (value & 0x01) != 0
	result := value >> 1
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) rr(value uint8) uint8 {
	oldCarry := c.register.f.carry
	c.register.f.carry = (value & 0x01) != 0
	result := value >> 1
	if oldCarry {
		result |= 0x80
	}
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) rl(value uint8) uint8 {
	oldCarry := c.register.f.carry
	c.register.f.carry = (value & 0x80) != 0
	result := value << 1
	if oldCarry {
		result |= 0x01
	}
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) rrc(value uint8) uint8 {
	c.register.f.carry = (value & 0x01) != 0
	result := value >> 1
	if c.register.f.carry {
		result |= 0x80
	}
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) rlc(value uint8) uint8 {
	c.register.f.carry = (value & 0x80) != 0
	result := value << 1
	if c.register.f.carry {
		result |= 0x01
	}
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) sra(value uint8) uint8 {
	c.register.f.carry = (value & 0x01) != 0
	result := value >> 1
	if (value & 0x80) != 0 {
		result |= 0x80
	}
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) sla(value uint8) uint8 {
	c.register.f.carry = (value & 0x80) != 0
	result := value << 1
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	return result
}

func (c *CPU) swap(value uint8) uint8 {
	result := (value >> 4) | (value << 4)
	c.register.f.zero = result == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = false
	return result
}

func (c *CPU) executeJP(instruction Instruction) int {
	shouldJump := false
	switch instruction.Jump {
	case JumpNotZero:
		shouldJump = !c.register.f.zero
	case JumpZero:
		shouldJump = c.register.f.zero
	case JumpNotCarry:
		shouldJump = !c.register.f.carry
	case JumpCarry:
		shouldJump = c.register.f.carry
	case JumpAlways:
		shouldJump = true
	}

	if shouldJump {
		low := uint16(c.bus.ReadByte(c.pc + 1))
		high := uint16(c.bus.ReadByte(c.pc + 2))
		c.pc = (high << 8) | low
		return 4 // JP takes 4 cycles when jumping
	}
	return 3 // JP takes 3 cycles when not jumping
}

func (c *CPU) executeJR(instruction Instruction) int {
	shouldJump := false
	switch instruction.Jump {
	case JumpNotZero:
		shouldJump = !c.register.f.zero
	case JumpZero:
		shouldJump = c.register.f.zero
	case JumpNotCarry:
		shouldJump = !c.register.f.carry
	case JumpCarry:
		shouldJump = c.register.f.carry
	case JumpAlways:
		shouldJump = true
	}

	if shouldJump {
		offset := int8(c.bus.ReadByte(c.pc + 1))
		c.pc = uint16(int32(c.pc) + int32(offset) + 2)
		return 3 // JR takes 3 cycles when jumping
	}
	c.pc += 2
	return 2 // JR takes 2 cycles when not jumping
}

func (c *CPU) executeJPI() int {
	c.pc = c.register.getHL()
	return 1
}

func (c *CPU) readNextByte() uint8 {
	return c.bus.ReadByte(c.pc + 1)
}

func (c *CPU) readNextWord() uint16 {
	low := uint16(c.bus.ReadByte(c.pc + 1))
	high := uint16(c.bus.ReadByte(c.pc + 2))
	return (high << 8) | low
}

func (c *CPU) executeLD(instruction Instruction) int {
	switch instruction.LoadType {
	case LoadByte:
		sourceValue := c.getLoadSourceValue(instruction.LoadSource)
		c.setLoadTargetValue(instruction.LoadTarget, sourceValue)
		// LD r,r = 1 cycle, LD r,d8 = 2 cycles, LD r,(HL) = 2 cycles
		if instruction.LoadSource == LoadSourceD8 {
			return 2
		}
		if instruction.LoadSource == LoadSourceHLI || instruction.LoadSource == LoadSourceHLD {
			return 2
		}
		if instruction.LoadTarget == LoadTargetHL {
			return 2
		}
		return 1
	case LoadWord:
		value := c.readNextWord()
		switch instruction.LoadTarget {
		case LoadTargetBC:
			c.register.setBC(value)
		case LoadTargetDE:
			c.register.setDE(value)
		case LoadTargetHL:
			c.register.setHL(value)
		case LoadTargetD16:
			c.sp = value
		}
		return 3 // LD rr,nn = 3 cycles
	case LoadAFromIndirect:
		address := c.getIndirectAddressFromSource(instruction.LoadSource)
		c.register.a = c.bus.ReadByte(address)
		return 2 // LD A,(rr) = 2 cycles
	case LoadIndirectFromA:
		address := c.getIndirectAddress(instruction.LoadTarget)
		c.bus.WriteByte(address, c.register.a)
		return 2 // LD (rr),A = 2 cycles
	case LoadAFromByteAddress:
		address := uint16(0xFF00) + uint16(c.readNextByte())
		c.register.a = c.bus.ReadByte(address)
		return 3 // LDH A,(n) = 3 cycles
	case LoadByteAddressFromA:
		address := uint16(0xFF00) + uint16(c.readNextByte())
		c.bus.WriteByte(address, c.register.a)
		return 3 // LDH (n),A = 3 cycles
	}
	return 1
}

func (c *CPU) getLoadSourceValue(source LoadSource) uint8 {
	switch source {
	case LoadSourceA:
		return c.register.a
	case LoadSourceB:
		return c.register.b
	case LoadSourceC:
		return c.register.c
	case LoadSourceD:
		return c.register.d
	case LoadSourceE:
		return c.register.e
	case LoadSourceH:
		return c.register.h
	case LoadSourceL:
		return c.register.l
	case LoadSourceD8:
		return c.readNextByte()
	case LoadSourceHLI:
		addr := c.register.getHL()
		value := c.bus.ReadByte(addr)
		c.register.setHL(addr + 1)
		return value
	case LoadSourceHLD:
		addr := c.register.getHL()
		value := c.bus.ReadByte(addr)
		c.register.setHL(addr - 1)
		return value
	default:
		panic("TODO: implement other sources")
	}
}

func (c *CPU) setLoadTargetValue(target LoadTarget, value uint8) {
	switch target {
	case LoadTargetA:
		c.register.a = value
	case LoadTargetB:
		c.register.b = value
	case LoadTargetC:
		c.register.c = value
	case LoadTargetD:
		c.register.d = value
	case LoadTargetE:
		c.register.e = value
	case LoadTargetH:
		c.register.h = value
	case LoadTargetL:
		c.register.l = value
	case LoadTargetHLI:
		addr := c.register.getHL()
		c.bus.WriteByte(addr, value)
		c.register.setHL(addr + 1)
	case LoadTargetHLD:
		addr := c.register.getHL()
		c.bus.WriteByte(addr, value)
		c.register.setHL(addr - 1)
	default:
		panic("TODO: implement other targets")
	}
}

func (c *CPU) getIndirectAddress(target LoadTarget) uint16 {
	switch target {
	case LoadTargetBC:
		return c.register.getBC()
	case LoadTargetDE:
		return c.register.getDE()
	case LoadTargetHL:
		return c.register.getHL()
	case LoadTargetD16:
		return c.readNextWord()
	default:
		return 0
	}
}

func (c *CPU) getIndirectAddressFromSource(source LoadSource) uint16 {
	switch source {
	case LoadSourceBC:
		return c.register.getBC()
	case LoadSourceDE:
		return c.register.getDE()
	case LoadSourceHL:
		return c.register.getHL()
	case LoadSourceD16:
		return c.readNextWord()
	default:
		return 0
	}
}

func (c *CPU) executePUSH(instruction Instruction) int {
	value := c.getStackValue(instruction.Stack)
	c.push(value)
	return 4
}

func (c *CPU) executePOP(instruction Instruction) int {
	result := c.pop()
	c.setStackValue(instruction.Stack, result)
	return 3
}

func (c *CPU) getStackValue(target StackTarget) uint16 {
	switch target {
	case StackTargetBC:
		return c.register.getBC()
	case StackTargetDE:
		return c.register.getDE()
	case StackTargetHL:
		return c.register.getHL()
	case StackTargetAF:
		return c.register.getAF()
	default:
		panic("TODO: support more stack targets")
	}
}

func (c *CPU) setStackValue(target StackTarget, value uint16) {
	switch target {
	case StackTargetBC:
		c.register.setBC(value)
	case StackTargetDE:
		c.register.setDE(value)
	case StackTargetHL:
		c.register.setHL(value)
	case StackTargetAF:
		c.register.setAF(value)
	default:
		panic("TODO: support more stack targets")
	}
}

func (c *CPU) push(value uint16) {
	c.sp = c.sp - 1
	c.bus.WriteByte(c.sp, uint8((value&0xFF00)>>8))

	c.sp = c.sp - 1
	c.bus.WriteByte(c.sp, uint8(value&0xFF))
}

func (c *CPU) pop() uint16 {
	lsb := uint16(c.bus.ReadByte(c.sp))
	c.sp = c.sp + 1

	msb := uint16(c.bus.ReadByte(c.sp))
	c.sp = c.sp + 1

	return (msb << 8) | lsb
}

func (c *CPU) executeCALL(instruction Instruction) int {
	shouldJump := c.getJumpCondition(instruction.Jump)
	nextPC := c.pc + 3
	if shouldJump {
		c.push(nextPC)
		c.pc = c.readNextWord()
	} else {
		c.pc = nextPC
	}
	return 6
}

func (c *CPU) executeRET(instruction Instruction) int {
	shouldJump := c.getJumpCondition(instruction.Jump)
	if shouldJump {
		c.pc = c.pop()
	} else {
		c.pc = c.pc + 1
	}
	return 4
}

func (c *CPU) getJumpCondition(jump JumpTest) bool {
	switch jump {
	case JumpNotZero:
		return !c.register.f.zero
	case JumpZero:
		return c.register.f.zero
	case JumpNotCarry:
		return !c.register.f.carry
	case JumpCarry:
		return c.register.f.carry
	case JumpAlways:
		return true
	default:
		return false
	}
}

func (c *CPU) executeNOP() int {
	return 1
}

func (c *CPU) executeHALT() int {
	c.isHalted = true
	return 1
}

func (c *CPU) executeDI() int {
	c.interruptsEnabled = false
	return 1
}

func (c *CPU) executeEI() int {
	c.interruptsEnabled = true
	return 1
}

func (c *CPU) SetInterruptsEnabled(enabled bool) {
	c.interruptsEnabled = enabled
}

// CheckAndServiceInterrupts checks for pending interrupts and services them
// Returns true if an interrupt was serviced (which adds 20 cycles)
func (c *CPU) CheckAndServiceInterrupts() bool {
	if !c.interruptsEnabled {
		return false
	}

	if vector, ok := c.bus.hardware.CheckInterrupts(); ok {
		c.interruptsEnabled = false
		c.push(c.pc)
		c.pc = vector
		return true
	}
	return false
}
