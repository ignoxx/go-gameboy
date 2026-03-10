package cpu

type Register struct {
	a uint8
	b uint8
	c uint8
	d uint8
	e uint8
	f FlagRegister
	h uint8
	l uint8
}

func (r *Register) getAF() uint16 {
	return uint16(r.a)<<8 | uint16(r.f.ToByte())
}

func (r *Register) setAF(value uint16) {
	r.a = uint8((value & 0xFF00) >> 8)
	r.f = FlagfromByte(uint8(value & 0xFF))
}

func (r *Register) getBC() uint16 {
	return uint16(r.b)<<8 | uint16(r.c)
}

func (r *Register) setBC(value uint16) {
	r.b = uint8((value & 0xFF00) >> 8)
	r.c = uint8(value & 0xFF)
}

func (r *Register) getDE() uint16 {
	return uint16(r.d)<<8 | uint16(r.e)
}

func (r *Register) setDE(value uint16) {
	r.d = uint8((value & 0xFF00) >> 8)
	r.e = uint8(value & 0xFF)
}

func (r *Register) getHL() uint16 {
	return uint16(r.h)<<8 | uint16(r.l)
}

func (r *Register) setHL(value uint16) {
	r.h = uint8((value & 0xFF00) >> 8)
	r.l = uint8(value & 0xFF)
}

const (
	FlagZero      = 1 << 7
	FlagSubtract  = 1 << 6
	FlagHalfCarry = 1 << 5
	FlagCarry     = 1 << 4
)

type FlagRegister struct {
	zero      bool
	subtract  bool
	halfCarry bool
	carry     bool
}

func (f *FlagRegister) ToByte() uint8 {
	var result uint8
	if f.zero {
		result |= FlagZero
	}

	if f.subtract {
		result |= FlagSubtract
	}

	if f.halfCarry {
		result |= FlagHalfCarry
	}

	if f.carry {
		result |= FlagCarry
	}

	return result
}

func FlagfromByte(b uint8) FlagRegister {
	return FlagRegister{
		zero:      b&FlagZero != 0,
		subtract:  b&FlagSubtract != 0,
		halfCarry: b&FlagHalfCarry != 0,
		carry:     b&FlagCarry != 0,
	}
}
