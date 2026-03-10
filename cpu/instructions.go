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
	Bit    uint8
}
