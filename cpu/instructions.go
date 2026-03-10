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
)

type Instruction struct {
	Type   InstructionType
	Target ArithmeticTarget
	Jump   JumpTest
	Bit    uint8
	Length uint16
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
	case 0x02:
		return Instruction{Type: InstAddHL, Target: TargetBC, Length: 1}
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

	default:
		panic("Unknown instruction")
	}
}

func InstructionFromByteCB(b byte) Instruction {
	register := (b >> 3) & 0x07
	bit := b & 0x07

	targets := []ArithmeticTarget{TargetB, TargetC, TargetD, TargetE, TargetH, TargetL, TargetA}
	target := targets[register]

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
