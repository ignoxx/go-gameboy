package cpu

type InstructionType uint8

const (
	InstAdd InstructionType = iota
	InstAddHL
	InstAdc
	InstSub
	InstSbc
	InstAnd
	InstOr
	InstXor
	InstCp
	InstInc
	InstDec
	InstCcf
	InstScf
	InstRra
	InstRla
	InstRrca
	InstRrla
	InstCpl
	InstBit
	InstSet
	InstRes
	InstSrl
	InstRr
	InstRl
	InstRrc
	InstRlc
	InstSra
	InstSla
	InstSwap
	InstJP
	InstJR
	InstJPI
	InstLD
	InstPUSH
	InstPOP
	InstCALL
	InstRET
	InstNOP
	InstHALT
	InstDI
	InstEI
)

type ArithmeticTarget uint8

const (
	TargetA ArithmeticTarget = iota
	TargetB
	TargetC
	TargetD
	TargetE
	TargetH
	TargetL

	TargetBC
	TargetDE
	TargetHL

	TargetHLI
	TargetD8
)

type LoadType uint8

const (
	LoadByte LoadType = iota
	LoadWord
	LoadAFromIndirect
	LoadIndirectFromA
	LoadAFromByteAddress
	LoadByteAddressFromA
)

type LoadTarget uint8

const (
	LoadTargetA LoadTarget = iota
	LoadTargetB
	LoadTargetC
	LoadTargetD
	LoadTargetE
	LoadTargetH
	LoadTargetL
	LoadTargetHLI
	LoadTargetHLD
	LoadTargetBC
	LoadTargetDE
	LoadTargetHL
	LoadTargetD16
)

type LoadSource uint8

const (
	LoadSourceA LoadSource = iota
	LoadSourceB
	LoadSourceC
	LoadSourceD
	LoadSourceE
	LoadSourceH
	LoadSourceL
	LoadSourceHLI
	LoadSourceHLD
	LoadSourceD8
	LoadSourceD16
	LoadSourceBC
	LoadSourceDE
	LoadSourceHL
)

type StackTarget uint8

const (
	StackTargetBC StackTarget = iota
	StackTargetDE
	StackTargetHL
	StackTargetAF
)

type Instruction struct {
	Type       InstructionType
	Target     ArithmeticTarget
	Jump       JumpTest
	Bit        uint8
	Length     uint16
	LoadType   LoadType
	LoadTarget LoadTarget
	LoadSource LoadSource
	Stack      StackTarget
}

type JumpTest uint8

const (
	JumpNotZero JumpTest = iota
	JumpZero
	JumpNotCarry
	JumpCarry
	JumpAlways
)

func InstructionFromByte(b byte) Instruction {
	switch b {
	case 0x00:
		return Instruction{Type: InstNOP, Length: 1}
	case 0x76:
		return Instruction{Type: InstHALT, Length: 1}
	case 0x02:
		return Instruction{Type: InstAddHL, Target: TargetBC, Length: 1}
	case 0x03:
		return Instruction{Type: InstInc, Target: TargetBC, Length: 1}
	case 0x13:
		return Instruction{Type: InstInc, Target: TargetDE, Length: 1}

	case 0x80:
		return Instruction{Type: InstAdd, Target: TargetB, Length: 1}
	case 0x81:
		return Instruction{Type: InstAdd, Target: TargetC, Length: 1}
	case 0x82:
		return Instruction{Type: InstAdd, Target: TargetD, Length: 1}
	case 0x83:
		return Instruction{Type: InstAdd, Target: TargetE, Length: 1}
	case 0x84:
		return Instruction{Type: InstAdd, Target: TargetH, Length: 1}
	case 0x85:
		return Instruction{Type: InstAdd, Target: TargetL, Length: 1}
	case 0x86:
		return Instruction{Type: InstAdd, Target: TargetHL, Length: 1}
	case 0x87:
		return Instruction{Type: InstAdd, Target: TargetA, Length: 1}

	case 0x88:
		return Instruction{Type: InstAdc, Target: TargetB, Length: 1}
	case 0x89:
		return Instruction{Type: InstAdc, Target: TargetC, Length: 1}
	case 0x8A:
		return Instruction{Type: InstAdc, Target: TargetD, Length: 1}
	case 0x8B:
		return Instruction{Type: InstAdc, Target: TargetE, Length: 1}
	case 0x8C:
		return Instruction{Type: InstAdc, Target: TargetH, Length: 1}
	case 0x8D:
		return Instruction{Type: InstAdc, Target: TargetL, Length: 1}
	case 0x8E:
		return Instruction{Type: InstAdc, Target: TargetHL, Length: 1}
	case 0x8F:
		return Instruction{Type: InstAdc, Target: TargetA, Length: 1}

	case 0x90:
		return Instruction{Type: InstSub, Target: TargetB, Length: 1}
	case 0x91:
		return Instruction{Type: InstSub, Target: TargetC, Length: 1}
	case 0x92:
		return Instruction{Type: InstSub, Target: TargetD, Length: 1}
	case 0x93:
		return Instruction{Type: InstSub, Target: TargetE, Length: 1}
	case 0x94:
		return Instruction{Type: InstSub, Target: TargetH, Length: 1}
	case 0x95:
		return Instruction{Type: InstSub, Target: TargetL, Length: 1}
	case 0x96:
		return Instruction{Type: InstSub, Target: TargetHL, Length: 1}
	case 0x97:
		return Instruction{Type: InstSub, Target: TargetA, Length: 1}

	case 0x98:
		return Instruction{Type: InstSbc, Target: TargetB, Length: 1}
	case 0x99:
		return Instruction{Type: InstSbc, Target: TargetC, Length: 1}
	case 0x9A:
		return Instruction{Type: InstSbc, Target: TargetD, Length: 1}
	case 0x9B:
		return Instruction{Type: InstSbc, Target: TargetE, Length: 1}
	case 0x9C:
		return Instruction{Type: InstSbc, Target: TargetH, Length: 1}
	case 0x9D:
		return Instruction{Type: InstSbc, Target: TargetL, Length: 1}
	case 0x9E:
		return Instruction{Type: InstSbc, Target: TargetHL, Length: 1}
	case 0x9F:
		return Instruction{Type: InstSbc, Target: TargetA, Length: 1}

	case 0xA0:
		return Instruction{Type: InstAnd, Target: TargetB, Length: 1}
	case 0xA1:
		return Instruction{Type: InstAnd, Target: TargetC, Length: 1}
	case 0xA2:
		return Instruction{Type: InstAnd, Target: TargetD, Length: 1}
	case 0xA3:
		return Instruction{Type: InstAnd, Target: TargetE, Length: 1}
	case 0xA4:
		return Instruction{Type: InstAnd, Target: TargetH, Length: 1}
	case 0xA5:
		return Instruction{Type: InstAnd, Target: TargetL, Length: 1}
	case 0xA6:
		return Instruction{Type: InstAnd, Target: TargetHL, Length: 1}
	case 0xA7:
		return Instruction{Type: InstAnd, Target: TargetA, Length: 1}

	case 0xE6:
		return Instruction{Type: InstAnd, Target: TargetD8, Length: 2}

	case 0xA8:
		return Instruction{Type: InstXor, Target: TargetB, Length: 1}
	case 0xA9:
		return Instruction{Type: InstXor, Target: TargetC, Length: 1}
	case 0xAA:
		return Instruction{Type: InstXor, Target: TargetD, Length: 1}
	case 0xAB:
		return Instruction{Type: InstXor, Target: TargetE, Length: 1}
	case 0xAC:
		return Instruction{Type: InstXor, Target: TargetH, Length: 1}
	case 0xAD:
		return Instruction{Type: InstXor, Target: TargetL, Length: 1}
	case 0xAE:
		return Instruction{Type: InstXor, Target: TargetHL, Length: 1}
	case 0xAF:
		return Instruction{Type: InstXor, Target: TargetA, Length: 1}

	case 0xB0:
		return Instruction{Type: InstOr, Target: TargetB, Length: 1}
	case 0xB1:
		return Instruction{Type: InstOr, Target: TargetC, Length: 1}
	case 0xB2:
		return Instruction{Type: InstOr, Target: TargetD, Length: 1}
	case 0xB3:
		return Instruction{Type: InstOr, Target: TargetE, Length: 1}
	case 0xB4:
		return Instruction{Type: InstOr, Target: TargetH, Length: 1}
	case 0xB5:
		return Instruction{Type: InstOr, Target: TargetL, Length: 1}
	case 0xB6:
		return Instruction{Type: InstOr, Target: TargetHL, Length: 1}
	case 0xB7:
		return Instruction{Type: InstOr, Target: TargetA, Length: 1}

	case 0xB8:
		return Instruction{Type: InstCp, Target: TargetB, Length: 1}
	case 0xB9:
		return Instruction{Type: InstCp, Target: TargetC, Length: 1}
	case 0xBA:
		return Instruction{Type: InstCp, Target: TargetD, Length: 1}
	case 0xBB:
		return Instruction{Type: InstCp, Target: TargetE, Length: 1}
	case 0xBC:
		return Instruction{Type: InstCp, Target: TargetH, Length: 1}
	case 0xBD:
		return Instruction{Type: InstCp, Target: TargetL, Length: 1}
	case 0xBE:
		return Instruction{Type: InstCp, Target: TargetHL, Length: 1}
	case 0xBF:
		return Instruction{Type: InstCp, Target: TargetA, Length: 1}

	case 0x04:
		return Instruction{Type: InstInc, Target: TargetB, Length: 1}
	case 0x0C:
		return Instruction{Type: InstInc, Target: TargetC, Length: 1}
	case 0x14:
		return Instruction{Type: InstInc, Target: TargetD, Length: 1}
	case 0x1C:
		return Instruction{Type: InstInc, Target: TargetE, Length: 1}
	case 0x24:
		return Instruction{Type: InstInc, Target: TargetH, Length: 1}
	case 0x2C:
		return Instruction{Type: InstInc, Target: TargetL, Length: 1}
	case 0x23:
		return Instruction{Type: InstInc, Target: TargetHLI, Length: 1}
	case 0x34:
		return Instruction{Type: InstInc, Target: TargetHL, Length: 1}

	case 0x05:
		return Instruction{Type: InstDec, Target: TargetB, Length: 1}
	case 0x0D:
		return Instruction{Type: InstDec, Target: TargetC, Length: 1}
	case 0x15:
		return Instruction{Type: InstDec, Target: TargetD, Length: 1}
	case 0x1D:
		return Instruction{Type: InstDec, Target: TargetE, Length: 1}
	case 0x25:
		return Instruction{Type: InstDec, Target: TargetH, Length: 1}
	case 0x2D:
		return Instruction{Type: InstDec, Target: TargetL, Length: 1}
	case 0x35:
		return Instruction{Type: InstDec, Target: TargetHL, Length: 1}

	case 0x2F:
		return Instruction{Type: InstCpl, Length: 1}
	case 0x3F:
		return Instruction{Type: InstCcf, Length: 1}
	case 0x37:
		return Instruction{Type: InstScf, Length: 1}

	case 0x07:
		return Instruction{Type: InstRrla, Length: 1}
	case 0x0F:
		return Instruction{Type: InstRrca, Length: 1}
	case 0x17:
		return Instruction{Type: InstRla, Length: 1}
	case 0x1F:
		return Instruction{Type: InstRra, Length: 1}

	case 0xC3:
		return Instruction{Type: InstJP, Jump: JumpAlways, Length: 3}
	case 0xC2:
		return Instruction{Type: InstJP, Jump: JumpNotZero, Length: 3}
	case 0xCA:
		return Instruction{Type: InstJP, Jump: JumpZero, Length: 3}
	case 0xD2:
		return Instruction{Type: InstJP, Jump: JumpNotCarry, Length: 3}
	case 0xDA:
		return Instruction{Type: InstJP, Jump: JumpCarry, Length: 3}

	case 0x18:
		return Instruction{Type: InstJR, Jump: JumpAlways, Length: 2}
	case 0x20:
		return Instruction{Type: InstJR, Jump: JumpNotZero, Length: 2}
	case 0x28:
		return Instruction{Type: InstJR, Jump: JumpZero, Length: 2}
	case 0x30:
		return Instruction{Type: InstJR, Jump: JumpNotCarry, Length: 2}
	case 0x38:
		return Instruction{Type: InstJR, Jump: JumpCarry, Length: 2}

	case 0xE9:
		return Instruction{Type: InstJPI, Length: 1}

	case 0x01:
		return Instruction{Type: InstLD, LoadType: LoadWord, LoadTarget: LoadTargetBC, Length: 3}
	case 0x11:
		return Instruction{Type: InstLD, LoadType: LoadWord, LoadTarget: LoadTargetDE, Length: 3}
	case 0x21:
		return Instruction{Type: InstLD, LoadType: LoadWord, LoadTarget: LoadTargetHL, Length: 3}
	case 0x31:
		return Instruction{Type: InstLD, LoadType: LoadWord, LoadTarget: LoadTargetD16, Length: 3}

	case 0x12:
		return Instruction{Type: InstLD, LoadType: LoadIndirectFromA, LoadTarget: LoadTargetDE, Length: 1}
	case 0x22:
		return Instruction{Type: InstLD, LoadType: LoadIndirectFromA, LoadTarget: LoadTargetHLI, Length: 1}
	case 0x32:
		return Instruction{Type: InstLD, LoadType: LoadIndirectFromA, LoadTarget: LoadTargetHLD, Length: 1}

	case 0x0A:
		return Instruction{Type: InstLD, LoadType: LoadAFromIndirect, LoadSource: LoadSourceBC, Length: 1}
	case 0x1A:
		return Instruction{Type: InstLD, LoadType: LoadAFromIndirect, LoadSource: LoadSourceDE, Length: 1}
	case 0x2A:
		return Instruction{Type: InstLD, LoadType: LoadAFromIndirect, LoadSource: LoadSourceHLI, Length: 1}
	case 0x3A:
		return Instruction{Type: InstLD, LoadType: LoadAFromIndirect, LoadSource: LoadSourceHLD, Length: 1}

	case 0xE0:
		return Instruction{Type: InstLD, LoadType: LoadByteAddressFromA, Length: 2}
	case 0xF0:
		return Instruction{Type: InstLD, LoadType: LoadAFromByteAddress, Length: 2}
	case 0xEA:
		return Instruction{Type: InstLD, LoadType: LoadIndirectFromA, LoadTarget: LoadTargetD16, Length: 3}
	case 0xFA:
		return Instruction{Type: InstLD, LoadType: LoadAFromIndirect, LoadSource: LoadSourceD16, Length: 3}

	// LD B, r (0x40-0x47, skips 0x46 which is LD B, (HL))
	case 0x40, 0x41, 0x42, 0x43, 0x44, 0x45:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x40], LoadSource: LoadSourceB, Length: 1}
	case 0x47:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetB, LoadSource: LoadSourceA, Length: 1}
	// LD C, r (0x48-0x4F, skips 0x4E which is LD C, (HL))
	case 0x48, 0x49, 0x4A, 0x4B, 0x4C, 0x4D:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x48], LoadSource: LoadSourceC, Length: 1}
	case 0x4F:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetC, LoadSource: LoadSourceA, Length: 1}
	// LD D, r (0x50-0x57, skips 0x56 which is LD D, (HL))
	case 0x50, 0x51, 0x52, 0x53, 0x54, 0x55:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x50], LoadSource: LoadSourceD, Length: 1}
	case 0x57:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetD, LoadSource: LoadSourceA, Length: 1}
	// LD E, r (0x58-0x5F, skips 0x5E which is LD E, (HL))
	case 0x58, 0x59, 0x5A, 0x5B, 0x5C, 0x5D:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x58], LoadSource: LoadSourceE, Length: 1}
	case 0x5F:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetE, LoadSource: LoadSourceA, Length: 1}
	// LD H, r (0x60-0x67, skips 0x66 which is LD H, (HL))
	case 0x60, 0x61, 0x62, 0x63, 0x64, 0x65:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x60], LoadSource: LoadSourceH, Length: 1}
	case 0x67:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetH, LoadSource: LoadSourceA, Length: 1}
	// LD L, r (0x68-0x6F, skips 0x6E which is LD L, (HL))
	case 0x68, 0x69, 0x6A, 0x6B, 0x6C, 0x6D:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x68], LoadSource: LoadSourceL, Length: 1}
	case 0x6F:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetL, LoadSource: LoadSourceA, Length: 1}
	// LD (HL), r (0x70-0x77, skips 0x76 which is HALT)
	case 0x70, 0x71, 0x72, 0x73, 0x74, 0x75:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[b-0x70], LoadSource: LoadSourceHLI, Length: 1}
	case 0x77:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetA, LoadSource: LoadSourceHLI, Length: 1}
	case 0x78, 0x79, 0x7A, 0x7B, 0x7C, 0x7D:
		sources := []LoadSource{LoadSourceB, LoadSourceC, LoadSourceD, LoadSourceE, LoadSourceH, LoadSourceL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetA, LoadSource: sources[b-0x78], Length: 1}
	case 0x7F:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetA, LoadSource: LoadSourceA, Length: 1}

	case 0x06, 0x0E, 0x16, 0x1E, 0x26, 0x2E:
		targets := []LoadTarget{LoadTargetB, LoadTargetC, LoadTargetD, LoadTargetE, LoadTargetH, LoadTargetL}
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: targets[(b-0x06)/8], LoadSource: LoadSourceD8, Length: 2}

	case 0x3E:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetA, LoadSource: LoadSourceD8, Length: 2}

	case 0x36:
		return Instruction{Type: InstLD, LoadType: LoadByte, LoadTarget: LoadTargetHLI, LoadSource: LoadSourceD8, Length: 2}

	case 0x33:
		return Instruction{Type: InstInc, Target: TargetHLI, Length: 1}

	// DEC rr (16-bit decrement)
	case 0x0B:
		return Instruction{Type: InstDec, Target: TargetBC, Length: 1}
	case 0x1B:
		return Instruction{Type: InstDec, Target: TargetDE, Length: 1}
	case 0x2B:
		return Instruction{Type: InstDec, Target: TargetHLI, Length: 1}
	case 0x3B:
		return Instruction{Type: InstDec, Target: TargetHLI, Length: 1}

	case 0xC5:
		return Instruction{Type: InstPUSH, Stack: StackTargetBC, Length: 1}
	case 0xD5:
		return Instruction{Type: InstPUSH, Stack: StackTargetDE, Length: 1}
	case 0xE5:
		return Instruction{Type: InstPUSH, Stack: StackTargetHL, Length: 1}
	case 0xF5:
		return Instruction{Type: InstPUSH, Stack: StackTargetAF, Length: 1}

	case 0xC1:
		return Instruction{Type: InstPOP, Stack: StackTargetBC, Length: 1}
	case 0xD1:
		return Instruction{Type: InstPOP, Stack: StackTargetDE, Length: 1}
	case 0xE1:
		return Instruction{Type: InstPOP, Stack: StackTargetHL, Length: 1}
	case 0xF1:
		return Instruction{Type: InstPOP, Stack: StackTargetAF, Length: 1}

	case 0xCD:
		return Instruction{Type: InstCALL, Jump: JumpAlways, Length: 3}
	case 0xC4:
		return Instruction{Type: InstCALL, Jump: JumpNotZero, Length: 3}
	case 0xCC:
		return Instruction{Type: InstCALL, Jump: JumpZero, Length: 3}
	case 0xD4:
		return Instruction{Type: InstCALL, Jump: JumpNotCarry, Length: 3}
	case 0xDC:
		return Instruction{Type: InstCALL, Jump: JumpCarry, Length: 3}

	case 0xC9:
		return Instruction{Type: InstRET, Jump: JumpAlways, Length: 1}
	case 0xC0:
		return Instruction{Type: InstRET, Jump: JumpNotZero, Length: 1}
	case 0xC8:
		return Instruction{Type: InstRET, Jump: JumpZero, Length: 1}
	case 0xD0:
		return Instruction{Type: InstRET, Jump: JumpNotCarry, Length: 1}
	case 0xD8:
		return Instruction{Type: InstRET, Jump: JumpCarry, Length: 1}
	case 0xF3:
		return Instruction{Type: InstDI, Length: 1}
	case 0xFB:
		return Instruction{Type: InstEI, Length: 1}
	case 0xFE:
		return Instruction{Type: InstCp, Target: TargetD8, Length: 2}

	default:
		return Instruction{Type: InstNOP, Length: 1}
	}
}

func InstructionFromByteCB(b byte) Instruction {
	register := (b >> 3) & 0x07
	bit := b & 0x07

	var target ArithmeticTarget
	switch register {
	case 0:
		target = TargetB
	case 1:
		target = TargetC
	case 2:
		target = TargetD
	case 3:
		target = TargetE
	case 4:
		target = TargetH
	case 5:
		target = TargetL
	case 6:
		target = TargetHL // (HL) - memory at HL address
	case 7:
		target = TargetA
	}

	switch {
	case b <= 0x07:
		return Instruction{Type: InstRlc, Target: target, Length: 2}
	case b >= 0x08 && b <= 0x0F:
		return Instruction{Type: InstRrc, Target: target, Length: 2}
	case b >= 0x10 && b <= 0x17:
		return Instruction{Type: InstRl, Target: target, Length: 2}
	case b >= 0x18 && b <= 0x1F:
		return Instruction{Type: InstRr, Target: target, Length: 2}
	case b >= 0x20 && b <= 0x27:
		return Instruction{Type: InstSla, Target: target, Length: 2}
	case b >= 0x28 && b <= 0x2F:
		return Instruction{Type: InstSra, Target: target, Length: 2}
	case b >= 0x30 && b <= 0x37:
		return Instruction{Type: InstSwap, Target: target, Length: 2}
	case b >= 0x38 && b <= 0x3F:
		return Instruction{Type: InstSrl, Target: target, Length: 2}
	case b >= 0x40 && b <= 0x7F:
		return Instruction{Type: InstBit, Target: target, Bit: bit, Length: 2}
	case b >= 0x80 && b <= 0xBF:
		return Instruction{Type: InstRes, Target: target, Bit: bit, Length: 2}
	case b >= 0xC0:
		return Instruction{Type: InstSet, Target: target, Bit: bit, Length: 2}
	default:
		panic("Unknown CB instruction")
	}
}

func DecodeInstruction(b byte) Instruction {
	if b == 0xCB {
		return InstructionFromByteCB(b)
	}
	return InstructionFromByte(b)
}
