package cpu

const MemorySize = 64 * 1024

type MemoryBus struct {
	memory [MemorySize]uint8
}

func (mb *MemoryBus) ReadByte(address uint16) uint8 {
	return mb.memory[address]
}

type CPU struct {
	register Register
	pc       uint16
	bus      MemoryBus
}

func (c *CPU) Step() {
	instructionByte := c.bus.ReadByte(c.pc)
	i := DecodeInstruction(instructionByte)
	c.Execute(i)
}

func (c *CPU) Execute(instruction Instruction) {
	switch instruction.Type {
	case InstAdd:
		c.executeAdd(instruction)
	case InstAddHL:
		c.executeAddHL(instruction)
	case InstAdc:
		c.executeAdc(instruction)
	case InstSub:
		c.executeSub(instruction)
	case InstSbc:
		c.executeSbc(instruction)
	case InstAnd:
		c.executeAnd(instruction)
	case InstOr:
		c.executeOr(instruction)
	case InstXor:
		c.executeXor(instruction)
	case InstCp:
		c.executeCp(instruction)
	case InstInc:
		c.executeInc(instruction)
	case InstDec:
		c.executeDec(instruction)
	case InstCcf:
		c.executeCcf()
	case InstScf:
		c.executeScf()
	case InstRra:
		c.executeRra()
	case InstRla:
		c.executeRla()
	case InstRrca:
		c.executeRrca()
	case InstRrla:
		c.executeRrla()
	case InstCpl:
		c.executeCpl()
	case InstBit:
		c.executeBit(instruction)
	case InstSet:
		c.executeSet(instruction)
	case InstRes:
		c.executeRes(instruction)
	case InstSrl:
		c.executeSrl(instruction)
	case InstRr:
		c.executeRr(instruction)
	case InstRl:
		c.executeRl(instruction)
	case InstRrc:
		c.executeRrc(instruction)
	case InstRlc:
		c.executeRlc(instruction)
	case InstSra:
		c.executeSra(instruction)
	case InstSla:
		c.executeSla(instruction)
	case InstSwap:
		c.executeSwap(instruction)
	case InstJP:
		c.executeJP(instruction)
	case InstJR:
		c.executeJR(instruction)
	case InstJPI:
		c.executeJPI()

	default:
		panic("Unknown instruction")
	}

	c.pc += instruction.Length
}

func (c *CPU) executeSbc(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeSub(instruction Instruction) {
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
	default:
		panic("Unknown target")

	}
}

func (c *CPU) executeAdc(instruction Instruction) {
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
	}
}

func (c *CPU) executeAddHL(instruction Instruction) {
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
}

func (c *CPU) executeAdd(instruction Instruction) {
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
	default:
		panic("Unknown target")

	}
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

func (c *CPU) executeAnd(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeOr(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeXor(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeCp(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeInc(instruction Instruction) {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.inc(c.register.a)
	case TargetB:
		c.register.b = c.inc(c.register.b)
	case TargetC:
		c.register.c = c.inc(c.register.c)
	case TargetD:
		c.register.d = c.inc(c.register.d)
	case TargetE:
		c.register.e = c.inc(c.register.e)
	case TargetH:
		c.register.h = c.inc(c.register.h)
	case TargetL:
		c.register.l = c.inc(c.register.l)
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeDec(instruction Instruction) {
	switch instruction.Target {
	case TargetA:
		c.register.a = c.dec(c.register.a)
	case TargetB:
		c.register.b = c.dec(c.register.b)
	case TargetC:
		c.register.c = c.dec(c.register.c)
	case TargetD:
		c.register.d = c.dec(c.register.d)
	case TargetE:
		c.register.e = c.dec(c.register.e)
	case TargetH:
		c.register.h = c.dec(c.register.h)
	case TargetL:
		c.register.l = c.dec(c.register.l)
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeCcf() {
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = !c.register.f.carry
}

func (c *CPU) executeScf() {
	c.register.f.subtract = false
	c.register.f.halfCarry = false
	c.register.f.carry = true
}

func (c *CPU) executeRra() {
	oldCarry := c.register.f.carry
	c.register.f.carry = (c.register.a & 0x01) != 0
	c.register.a = (c.register.a >> 1)
	if oldCarry {
		c.register.a |= 0x80
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
}

func (c *CPU) executeRla() {
	oldCarry := c.register.f.carry
	c.register.f.carry = (c.register.a & 0x80) != 0
	c.register.a = (c.register.a << 1)
	if oldCarry {
		c.register.a |= 0x01
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
}

func (c *CPU) executeRrca() {
	c.register.f.carry = (c.register.a & 0x01) != 0
	c.register.a = (c.register.a >> 1)
	if c.register.f.carry {
		c.register.a |= 0x80
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
}

func (c *CPU) executeRrla() {
	c.register.f.carry = (c.register.a & 0x80) != 0
	c.register.a = (c.register.a << 1)
	if c.register.f.carry {
		c.register.a |= 0x01
	}
	c.register.f.zero = false
	c.register.f.subtract = false
	c.register.f.halfCarry = false
}

func (c *CPU) executeCpl() {
	c.register.a = ^c.register.a
	c.register.f.subtract = true
	c.register.f.halfCarry = true
}

func (c *CPU) executeBit(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
	c.register.f.zero = (value & (1 << bit)) == 0
	c.register.f.subtract = false
	c.register.f.halfCarry = true
}

func (c *CPU) executeSet(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeRes(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeSrl(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeRr(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeRl(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeRrc(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeRlc(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeSra(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeSla(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
}

func (c *CPU) executeSwap(instruction Instruction) {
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
	default:
		panic("Unknown target")
	}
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

func (c *CPU) executeJP(instruction Instruction) {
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
	}
}

func (c *CPU) executeJR(instruction Instruction) {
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
	}
}

func (c *CPU) executeJPI() {
	c.pc = c.register.getHL()
}
