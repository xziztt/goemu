package cpu

import (
	"fmt"
	"math/bits"
)

func (c *CPU) MoveShiftedRegister(opcode uint16) {
	var (
		rd           = opcode & 0x7
		rs           = (opcode >> 3) & 0x7
		offset       = (opcode >> 6) & 0x1F
		op           = (opcode >> 11) & 0x3
		val, shifted uint32
	)

	// op can be LSL, LSR or ASR
	// get value from rs, shift and store into rd
	switch op {
	// LSL -> Shfit left and fill empty pos with 0
	case 0x0:
		val = (c.Registers.Common[rs] << offset)
		shifted = (c.Registers.Common[rs] >> (32 - offset)) & 0x1
		c.Registers.Common[rd] = val
	// LSR -> shift right, fill empty pos with 0
	case 0x1:
		// LSR#0/ASR#0 are interpreted as LSR#32/ASR#32
		if offset == 0 {
			offset = 32
		}
		val = (c.Registers.Common[rs] >> offset)
		shifted = (c.Registers.Common[rs] >> (offset - 1)) & 0x1
		c.Registers.Common[rd] = val
	// ASR -> arithmetic shift right, calc sign using int32() then shift
	case 0x2:
		if offset == 0 {
			offset = 32
		}
		val = uint32(int32(c.Registers.Common[rs]) >> offset)
		shifted = (c.Registers.Common[rs] >> (offset - 1)) & 0x1
		c.Registers.Common[rd] = val
	}

	// set flags, Z -> if res is 0, N -> bit 31 of val, C -> last bit shifted out bit
	if val == 0 {
		c.Registers.CPSR |= (1 << Z)
	} else {
		c.Registers.CPSR &^= (1 << Z)
	}

	if (val>>31)&0x1 == 1 {
		c.Registers.CPSR |= (1 << N)
	} else {
		c.Registers.CPSR &^= (1 << N)
	}

	if offset != 0 {
		if shifted == 1 {
			c.Registers.CPSR |= (1 << C)
		} else {
			c.Registers.CPSR &^= (1 << C)
		}
	}
}

func (c *CPU) AddSub(opcode uint16) {
	var (
		rd                        = opcode & 0x7
		rs                        = (opcode >> 3) & 0x7
		rn                        = (opcode >> 6) & 0x7
		nn                        = (opcode >> 6) & 0x7
		op                        = (opcode >> 9) & 0x3
		sum                       uint64
		val                       uint32
		carry                     uint32
		v                         uint32
		op1, op2                  uint32
		signop1, signop2, signRes uint32
	)

	signop1 = (c.Registers.Common[rs] >> 31) & 0x1
	op1 = c.Registers.Common[rs]
	switch op {
	// Add register
	case 0x0:
		sum = uint64(c.Registers.Common[rs]) + uint64(c.Registers.Common[rn])
		val = uint32(sum)
		signop2 = (c.Registers.Common[rn] >> 31) & 0x1
		c.Registers.Common[rd] = val
		if sum>>32 == 0x1 {
			carry = 1
		} else {
			carry = 0
		}
	case 0x1:
		op2 = c.Registers.Common[rn]
		val = uint32(int32(op1 - op2))
		c.Registers.Common[rd] = val
		signop2 = (op2 >> 31) & 0x1
		if op1 >= op2 {
			carry = 1
		} else {
			carry = 0
		}
		// for immediate, nn is 3 bits, hence when interpreted as signed 32 bit, it will always be pos
		// so no need to consider for V calc since the sign is always pos
	case 0x2:
		op264 := uint64(nn)
		sum = uint64(op1) + op264
		val = uint32(sum)
		c.Registers.Common[rd] = val
		signop2 = 0
		if sum>>32 == 0x1 {
			carry = 1
		} else {
			carry = 0
		}
	case 0x3:
		op2 = uint32(nn)
		val = op1 - op2
		c.Registers.Common[rd] = val
		signop2 = 0
		if op1 >= op2 {
			carry = 1
		} else {
			carry = 0
		}
	}

	// N,Z,C and V are affected
	if val == 0 {
		c.Registers.SetCPSRBit(Z, 1)
	} else {
		c.Registers.SetCPSRBit(Z, 0)
	}

	// for add C = carry past 31st bit, for sub c = 0 if borrow else c = 1
	if carry == 1 {
		c.Registers.SetCPSRBit(C, 1)
	} else {
		c.Registers.SetCPSRBit(C, 0)
	}

	if (val>>31)&0x1 == 1 {
		c.Registers.SetCPSRBit(N, 1)
	} else {
		c.Registers.SetCPSRBit(N, 0)
	}

	signRes = (val >> 31) & 0x1

	switch op {
	// in case of add, v = 1 in 2 cases -> op1 and op2 both pos and res neg, op1 and op2 both neg and res pos
	case 0x0, 0x2:
		if (signop1 == signop2) && (signRes != signop1) {
			v = 1
		} else {
			v = 0
		}
	// for sub, v = 1 cases -> op1 is neg, op2 is pos, res is pos. op1 is pos, op2 is neg, res is neg
	case 0x1, 0x3:
		if (signop1 != signop2) && (signRes != signop1) {
			v = 1
		} else {
			v = 0
		}
	}
	if v == 1 {
		c.Registers.SetCPSRBit(V, 1)
	} else {
		c.Registers.SetCPSRBit(V, 0)
	}
}

func (c *CPU) MovCmpAddSubImm(opcode uint16) {
	var (
		op                      = (opcode >> 11) & 0x3
		rd                      = (opcode >> 8) & 0x7
		nn                      = opcode & 0xFF
		val, carry, overflow, z uint32
		signOp1, signRes        uint32
		op1, op2                uint32
	)
	op1 = c.Registers.Common[rd]
	op2 = uint32(nn)

	carry = c.Registers.GetCPSRBit(C)
	overflow = c.Registers.GetCPSRBit(V)
	z = c.Registers.GetCPSRBit(Z)

	signOp1 = (op1 >> 31) & 0x1
	switch op {
	// MOV
	case 0x0:
		val = op2
		c.Registers.Common[rd] = val
		if nn == 0 {
			z = 1
		} else {
			z = 0
		}
	// CMP
	case 0x1:
		val = op1 - op2
		if op1 == uint32(nn) {
			z = 1
		} else {
			z = 0
		}

		if op1 >= op2 {
			carry = 1
		} else {
			carry = 0
		}

		signRes = (val >> 31) & 0x1
		// only case when overflow would occur is if op1 is negative and res is +ve because signop2 will always be 0
		if signOp1 == 1 && signRes == 0 {
			overflow = 1
		} else {
			overflow = 0
		}
	// ADD
	case 0x2:
		val64 := uint64(op1) + uint64(op2)
		val = uint32(val64)
		c.Registers.Common[rd] = val
		if val == 0 {
			z = 1
		} else {
			z = 0
		}
		signRes = (val >> 31) & 0x1
		// since signop2 is always 0, only case is if signop1 = 0 and signres is negative
		if signOp1 == 0 && signRes == 1 {
			overflow = 1
		} else {
			overflow = 0
		}
		// For add operation, if res does not fit in the 32 bit int var, then c = 1
		if uint32(val64>>32)&0x1 == 1 {
			carry = 1
		} else {
			carry = 0
		}
	// SUB
	case 0x3:
		val = c.Registers.Common[rd] - uint32(nn)
		c.Registers.Common[rd] = val
		if val == 0 {
			z = 1
		} else {
			z = 0
		}
		signRes = (val >> 31) & 0x1
		// signop2 will always be positive, hence only case is when signop1 = 1 and signres = 0
		if signOp1 == 1 && signRes == 0 {
			overflow = 1
		} else {
			overflow = 0
		}

		// for sub, if res >=0, that means no borrow, then c = 1 else 0
		if op1 >= op2 {
			carry = 1
		} else {
			carry = 0
		}
	}

	// N is the 31st bit of the value
	if (val>>31)&0x1 == 1 {
		c.Registers.SetCPSRBit(N, 1)
	} else {
		c.Registers.SetCPSRBit(N, 0)
	}

	c.Registers.SetCPSRBit(C, carry)
	c.Registers.SetCPSRBit(V, overflow)
	c.Registers.SetCPSRBit(Z, z)
}

func (c *CPU) ALUOperations(opcode uint16) {
	var (
		rd                        = opcode & 0x7
		rs                        = (opcode >> 3) & 0x7
		op                        = (opcode >> 6) & 0xF
		carry, v, op1, op2, val   uint32
		op1Sign, op2Sign, resSign uint32
	)

	op1 = c.Registers.Common[rd]
	op2 = c.Registers.Common[rs]
	op1Sign = (op1 >> 31) & 0x1
	op2Sign = (op2 >> 31) & 0x1
	carry = c.Registers.GetCPSRBit(C)
	v = c.Registers.GetCPSRBit(V)

	switch op {
	// AND
	case 0x0:
		val64 := uint64(op1) & uint64(op2)
		val = uint32(val64)
		resSign = (val >> 31) & 0x1
		c.Registers.Common[rd] = val

	// EOR
	case 0x1:
		val = op1 ^ op2
		c.Registers.Common[rd] = val
	// LSL
	case 0x2:
		rv := (op2 & 0xFF)
		val = op1 << rv
		c.Registers.Common[rd] = val
		// C is the last shifted out bit
		if rv != 0 {
			carry = (op1 >> (32 - rv)) & 0x1
		}
	// LSR
	case 0x3:
		rv := (op2 & 0xFF)
		val = op1 >> rv
		c.Registers.Common[rd] = val
		if rv != 0 {
			carry = (op1 >> (rv - 1)) & 0x1
		}

	// ASR
	case 0x4:
		rv := op2 & 0xFF
		// shift signed op1 by rv
		val = uint32(int32(op1) >> rv)
		c.Registers.Common[rd] = val
		// LSR/ASR#32 is redirected as opcode LSR/ASR#0
		// Each ASR fills the bit to the right with the sign bit, ie it moves leftmost 1 to the right and insert a 1 to the left of it
		if rv >= 32 {
			// carry bit is the last shifted bit out, hence this will always be the 31st bit (sign bit) if rv >= 32
			carry = (op1 >> 31) & 0x1
			// else rv will be the last shifted out bit
		} else if rv != 0 {
			carry = (op1 >> (rv - 1)) & 0x1
		}
	// ADC
	case 0x5:
		val64 := uint64(op1) + uint64(op2) + uint64(c.Registers.GetCPSRBit(C))
		val = uint32(val64)
		c.Registers.Common[rd] = val

		if (val64>>32)&0x1 == 1 {
			carry = 1
		} else {
			carry = 0
		}
		resSign = (val >> 31) & 0x1
		if op1Sign == op2Sign && op1Sign != resSign {
			v = 1
		} else {
			v = 0
		}
	// SBC
	case 0x6:
		val = op1 - op2 - uint32(1-carry)
		c.Registers.Common[rd] = val
		// need to consider the case where op2 + carry value overflows
		if uint64(op1) >= uint64(op2)+uint64((1-carry)) {
			carry = 1
		} else {
			carry = 0
		}

		resSign = (val >> 31) * 0x1
		if op1Sign != op2Sign && op1Sign != resSign {
			v = 1
		} else {
			v = 0
		}

	// ROR
	case 0x7:
		rv := op2 & 0xFF
		val = bits.RotateLeft32(op1, -int(rv))
		// if rv != 0, set to 31st bit of rotated value
		if rv != 0 {
			carry = (val >> 31) & 0x1
		}
		c.Registers.Common[rd] = val
	// TST
	case 0x8:
		val = op1 & op2
	// NEG
	case 0x9:
		val = 0 - op2
		c.Registers.Common[rd] = val
		if op2 == 0 {
			carry = 1
		} else {
			carry = 0
		}
		resSign = (val >> 31) & 0x1
		// op1 is always 0
		if op2 != 0 && (op2Sign == resSign) {
			v = 1
		} else {
			v = 0
		}

	// CMP
	case 0xA:
		val = op1 - op2
		if op1 >= op2 {
			carry = 1
		} else {
			carry = 0
		}
		resSign = (val >> 31) & 0x1
		if op1Sign != op2Sign && op1Sign != resSign {
			v = 1
		} else {
			v = 0
		}

	// CMN
	case 0xB:
		val64 := uint64(op1) + uint64(op2)
		val = uint32(val64)
		if (val64>>32)&0x1 == 1 {
			carry = 1
		} else {
			carry = 0
		}
		resSign = (val >> 31) & 0x1
		if op1Sign == op2Sign && op1Sign != resSign {
			v = 1
		} else {
			v = 0
		}
	// ORR
	case 0xC:
		val = op1 | op2
		c.Registers.Common[rd] = val
	// MUL
	case 0xD:
		val = op1 * op2
		c.Registers.Common[rd] = val
	// BIC
	case 0xE:
		val = op1 &^ op2
		c.Registers.Common[rd] = val
	// MVN
	case 0xF:
		val = ^op2
		c.Registers.Common[rd] = val
	}

	if val == 0 {
		c.Registers.SetCPSRBit(Z, 1)
	} else {
		c.Registers.SetCPSRBit(Z, 0)
	}

	// 31st bit is N
	if (val>>31)&0x1 == 1 {
		c.Registers.SetCPSRBit(N, 1)
	} else {
		c.Registers.SetCPSRBit(N, 0)
	}
	c.Registers.SetCPSRBit(C, carry)
	c.Registers.SetCPSRBit(V, v)
}

// Hi Register operations

func (c *CPU) HiRegisterOperations(opcode uint16) {
	var (
		rd   = uint32(opcode & 0x7)
		rs   = uint32((opcode >> 3) & 0x7)
		msbs = uint32((opcode >> 6) & 0x1)
		msbd = uint32((opcode >> 7) & 0x1)
		op   = uint32((opcode >> 8) & 0x3)
		val  uint32
	)

	rd = (msbd << 3) | rd
	rs = (msbs << 3) | rs
	switch op {
	// ADD
	// for ADD and MOV, if the destination register is PC, clear the last bit to half word align it
	case 0:
		val = c.Registers.Common[rd] + c.Registers.Common[rs]
		if rd == PC {
			val &^= uint32(0x1)
		}
		c.Registers.Common[rd] = val
	// CMP
	case 1:
		val = c.Registers.Common[rd] - c.Registers.Common[rs]
		// only CMP affects the CPSR flags
		if c.Registers.Common[rd] >= c.Registers.Common[rs] {
			c.Registers.SetCPSRBit(C, 1)
		} else {
			c.Registers.SetCPSRBit(C, 0)
		}

		if val == 0 {
			c.Registers.SetCPSRBit(Z, 1)
		} else {
			c.Registers.SetCPSRBit(Z, 0)
		}

		signOp1 := (c.Registers.Common[rd] >> 31) & 0x1
		signOp2 := (c.Registers.Common[rs] >> 31) & 0x1

		signRes := (val >> 31) & 0x1

		if (signOp1 != signOp2) && (signOp1 != signRes) {
			c.Registers.SetCPSRBit(V, 1)
		} else {
			c.Registers.SetCPSRBit(V, 0)
		}

		if (val>>31)&0x1 == 0x1 {
			c.Registers.SetCPSRBit(N, 1)
		} else {
			c.Registers.SetCPSRBit(N, 0)
		}

	// MOV
	case 2:
		val = c.Registers.Common[rs]
		if rd == PC {
			val &^= uint32(0x1)
		}
		c.Registers.Common[rd] = val
	// NOP is a special case of MOV where rd = rs
	// BX
	case 3:
		// BLX is unsupported for GBA
		// only need to handle BX
		val = c.Registers.Common[rs]
		// if bit 0 of Rs is 0, switch to ARM mode, else remain in THUMB mode
		switchToArm := (val & 0x1) == 0x0
		if switchToArm {
			c.Registers.SetCPSRBit(THUMB_CPSR, 0)
			// need to be word aligned since ARM mode, and set PC to word aligned value
			c.Registers.Common[PC] = (val &^ 0x3)
		} else {
			// Half word align for thumb
			c.Registers.Common[PC] = (val &^ 0x1)
		}
	}
}

// load pc + nn into rd
func (c *CPU) LoadPCRelative(opcode uint16) {
	var (
		nn = (opcode & 0xFF)
		rd = (opcode >> 8) & 0x7
	)

	loc := c.Registers.Common[rd] + uint32(nn)
	val := c.Bus.Read32(loc)

	c.Registers.Common[rd] = val
}

// load/store sign-extended byte/halfword
func (c *CPU) LoadStoreSignExtended(opcode uint16) {
	var (
		rd = (opcode & 0x7)
		rb = (opcode >> 3) & 0x7
		ro = (opcode >> 6) & 0x3
		op = (opcode >> 10) & 0x3
	)

	switch op {
	// STRH -> load rd into HW[rb + ro]
	case 0x0:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		c.Bus.Write16(loc, uint16(c.Registers.Common[rd]))
	// LDSB -> load sign extended 8 bits into Rd from rb + ro
	case 0x1:
		val8 := c.Bus.Read8(c.Registers.Common[ro] + c.Registers.Common[rb])
		c.Registers.Common[rd] = uint32(int8(val8))
	// LDRH -> load zero extended 16 bit
	case 0x2:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		// for LDRH, if addr is even, load directly, else load and rotate right by 8 bits
		c.Registers.Common[rd] = uint32(c.Bus.Read16(loc))
		if loc&0x1 == 1 {
			c.Registers.Common[rd] = bits.RotateLeft32(c.Registers.Common[rd], int(-8))
		}

	// LDSH -> load sign extended 16 bit
	case 0x3:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		// for LDSH, if addr is even, load 16 bits and sign extend, else load 8 bits and sign extend
		if loc&0x1 == 0 {
			c.Registers.Common[rd] = uint32(int16(c.Bus.Read16(loc)))
		} else {
			c.Registers.Common[rd] = uint32(int8(c.Bus.Read8(loc)))
		}
	}
}

// Load/Store with register offset
func (c *CPU) LoadStoreWithRegisterOffset(opcode uint32) {
	var (
		rd = opcode & 0x7
		rb = (opcode >> 3) & 0x7
		ro = (opcode >> 6) & 0x7
		op = (opcode >> 10) & 0x3
	)

	switch op {
	// STR
	case 0x0:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		c.Bus.Write32(loc, uint32(c.Registers.Common[rd]))
	// STRB
	case 0x1:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		c.Bus.Write8(loc, uint8(c.Registers.Common[rd]))
	// LDR
	case 0x2:
		// for LDR, in addition to loading, we need to rotate right by 8 * (value[loc] & 3) after reading the word aligned 32 bits
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		locAligned := loc &^ 3 // word align
		val := uint32(c.Bus.Read32(locAligned))
		c.Registers.Common[rd] = bits.RotateLeft32(val, -int((loc&3)*8))
	// LDRB
	case 0x3:
		loc := c.Registers.Common[rb] + c.Registers.Common[ro]
		c.Registers.Common[rd] = uint32(c.Bus.Read8(loc))
	}
}

// THUMB 9. load/store with imm offset

func (c *CPU) LoadStoreWithImmOffset(opcode uint16) {
	var (
		rd = (opcode & 0x7)
		rb = (opcode >> 3) & 0x7
		nn = uint32(opcode>>6) & 0x1F
		op = (opcode >> 11) & 0x3
	)

	switch op {
	// STR
	case 0x0:
		// nn denotes the number of words, effective offset will be nn * 4
		nn = (nn << 2)
		loc := c.Registers.Common[rb] + uint32(nn)
		c.Bus.Write32(loc, uint32(c.Registers.Common[rd]))
	// LDR
	case 0x1:
		// nn denotes the number of words, effective offset will be nn * 4
		nn = (nn << 2)
		// for LDR, rotate right by 8 * (value[loc] & 3) after reading word aligned 32 bit
		loc := c.Registers.Common[rb] + uint32(nn)
		locAligned := loc &^ 3 // clear last 2 bits to word align
		val := c.Bus.Read32(locAligned)
		c.Registers.Common[rd] = bits.RotateLeft32(val, -int((loc&3)*8))
	// STRB
	case 0x2:
		loc := c.Registers.Common[rb] + uint32(nn)
		c.Bus.Write8(loc, uint8(c.Registers.Common[rd]))
	// LDRB
	case 0x3:
		loc := c.Registers.Common[rb] + uint32(nn)
		c.Registers.Common[rd] = uint32(c.Bus.Read8(loc))
	}
}

// THUMB 10. load/store halfword

func (c *CPU) LoadStoreHalfWord(opcode uint16) {
	var (
		rd = opcode & 0x7
		rb = (opcode >> 3) & 0x7
		nn = (opcode >> 6) & 0x1F
		op = (opcode >> 11) & 0x1
	)
	switch op {
	// STRH
	case 0x0:
		nn = (nn << 1)
		loc := c.Registers.Common[rb] + uint32(nn)
		c.Bus.Write16(loc, uint16(c.Registers.Common[rd]))
	// LDRH
	case 0x1:
		nn = (nn << 1)
		loc := c.Registers.Common[rb] + uint32(nn)
		// half word align the loc
		locAligned := loc &^ 1
		// in case of an LDR (both HW and W), what GBA does is get the 16 bits, if last bit is 1, currently at odd location
		// if odd loc, byte align it and rotate the value so that the bits 0-7 is the actual loc we need to read, if last bit 0, no rotation
		val := uint32(c.Bus.Read16(locAligned))
		c.Registers.Common[rd] = bits.RotateLeft32(val, -int((loc&0x1)*8))
	}
}

// THUMB 11.Load Store SP Relative
func (c *CPU) LoadStoreSPRelative(opcode uint16) {
	var (
		nn = opcode & 0xFF
		rd = (opcode >> 8) & 0x7
		op = (opcode >> 11) & 0x1
	)

	switch op {
	// STR word
	case 0x0:
		nn = (nn << 2)
		loc := c.Registers.Common[SP] + uint32(nn)
		c.Bus.Write32(loc, c.Registers.Common[rd])
	// LDR word
	case 0x1:
		nn = (nn << 2)
		loc := c.Registers.Common[SP] + uint32(nn)
		// clear last 2 bits to word align
		locAligned := loc &^ 3
		// get aligned location, let's say it's addr 40, 41, 42, 43
		// now, to read 41, it needs to be at 0-7 bits
		// so rotate it by loc & 0x3 * 8 which gives you 01 * 8 which is 8 bits (41 is curr at 8-15)
		val := uint32(c.Bus.Read32(locAligned))
		c.Registers.Common[rd] = bits.RotateLeft32(val, -int((loc&0x3)*8))
	}
}

// THUMB 12: get relative address
func (c *CPU) GetRelativeAddress(opcode uint16) {
	var (
		nn = opcode & 0xFF
		rd = (opcode >> 8) & 0x7
		op = (opcode >> 11) & 0x1
	)

	switch op {
	// ADD  Rd,PC,#nn    ;Rd = (($+4) AND NOT 2) + nn
	case 0x0:
		nn = (nn << 2)
		val := (c.Registers.Common[PC] &^ 2) + uint32(nn)
		c.Registers.Common[rd] = val
	// ADD  Rd,SP,#nn    ;Rd = SP + nn
	case 0x1:
		nn = (nn << 2)
		val := c.Registers.Common[SP] + uint32(nn)
		c.Registers.Common[rd] = val
	}
}

// THUMB 13: add offset to stack pointer
func (c *CPU) AddOffsetToStackPointer(opcode uint16) {
	var (
		nn = opcode & 0x7F
		op = (opcode >> 7) & 0x1
	)
	offset := uint32(nn) << 2

	switch op {
	case 0x0:
		// scale nn
		c.Registers.Common[SP] = c.Registers.Common[SP] + offset
	case 0x1:
		c.Registers.Common[SP] = c.Registers.Common[SP] - offset
	}
}

// THUMB 14: push/pop registers

func (c *CPU) PushPopRegisters(opcode uint16) {
	var (
		rlist = opcode & 0xFF
		pclr  = (opcode >> 8) & 0x1
		op    = (opcode >> 11) & 0x1
	)

	switch op {
	// PUSH Rlist LR
	case 0x0:
		currSP := c.Registers.Common[SP]
		// start from 4 bytes below curr SP always, dp not overwrite curr top
		// order of storing into stack is always LR first, then r7 to r0
		if pclr == 1 {
			currSP -= 4
			c.Bus.Write32(currSP, c.Registers.Common[LR])
		}
		for i := 7; i >= 0; i-- {
			curr := (rlist >> i) & 0x1
			if curr == 1 {
				currSP -= 4
				c.Bus.Write32(currSP, c.Registers.Common[i])
			}
		}
		c.Registers.Common[SP] = currSP
	case 0x1:
		currSP := c.Registers.Common[SP]
		// start from SP, read the value at curr SP and load into registers in rlist starting from R0...R7 and PC if pclr is 1
		for i := range 8 {
			if (rlist>>i)&0x1 == 1 {
				c.Registers.Common[i] = c.Bus.Read32(currSP)
				currSP += 4
			}
		}

		if pclr == 1 {
			c.Registers.Common[PC] = c.Bus.Read32(currSP) &^ 1
			currSP += 4
		}
		c.Registers.Common[SP] = currSP
	}
}

// THUMB 15: multiple load/store

func (c *CPU) MultipleLoadStore(opcode uint16) {
	var (
		rlist = (opcode & 0xFF)
		rb    = (opcode >> 8) & 0x7
		op    = (opcode >> 11) & 0x1
	)
	switch op {
	// STMIA Rb!, {Rlist}, increment after
	// for STMIA: special case for rb: if rb is first, push current value of rb, if not first, push final value of rb into memory
	case 0x0:
		first := true
		currLoc := c.Registers.Common[rb]
		finalLoc := currLoc + uint32(bits.OnesCount16(rlist))*4
		for i := range 8 {
			if (rlist>>i)&0x1 == 1 {
				if !first && uint16(i) == rb {
					c.Bus.Write32(currLoc, finalLoc)
				} else {
					c.Bus.Write32(currLoc, c.Registers.Common[i])
				}
				currLoc += 4
				first = false
			}
		}
		c.Registers.Common[rb] = finalLoc
	// LDMIA
	// for LDMIA: special case for rb, if rb is a part of rlist, then keep the value that was loaded in, else write the final loc value
	case 0x1:
		override := false
		currLoc := c.Registers.Common[rb]
		for i := range 8 {
			if (rlist>>i)&0x1 == 1 {
				if uint16(i) == rb {
					override = true
				}
				c.Registers.Common[i] = c.Bus.Read32(currLoc)
				currLoc += 4
			}
		}
		if !override {
			c.Registers.Common[rb] = currLoc
		}
	}
}

// THUMB 16: conditional branch

func (c *CPU) ConditionalBranch(opcode uint16) {
	var (
		nn = opcode & 0xFF
		op = (opcode >> 8) & 0xF
	)

	switch op {
	// BEQ
	case 0x0:
		if c.Registers.GetCPSRBit(Z) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	// BNE
	case 0x1:
		if c.Registers.GetCPSRBit(Z) == 0 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	// BCS/BHS
	case 0x2:
		if c.Registers.GetCPSRBit(C) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0x3:
		if c.Registers.GetCPSRBit(C) == 0 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	// BMI
	case 0x4:
		if c.Registers.GetCPSRBit(N) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
		// BPL
	case 0x5:
		if c.Registers.GetCPSRBit(N) == 0 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0x6:
		if c.Registers.GetCPSRBit(V) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0x7:
		if c.Registers.GetCPSRBit(V) == 0 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0x8:
		if c.Registers.GetCPSRBit(Z) == 0 && c.Registers.GetCPSRBit(C) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0x9:
		if c.Registers.GetCPSRBit(C) == 0 || c.Registers.GetCPSRBit(Z) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0xA:
		if c.Registers.GetCPSRBit(N) == c.Registers.GetCPSRBit(V) {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0xB:
		if c.Registers.GetCPSRBit(N) != c.Registers.GetCPSRBit(V) {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0xC:
		if (c.Registers.GetCPSRBit(N) == c.Registers.GetCPSRBit(V)) && c.Registers.GetCPSRBit(Z) == 0 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	case 0xD:
		if (c.Registers.GetCPSRBit(N) != c.Registers.GetCPSRBit(V)) || c.Registers.GetCPSRBit(Z) == 1 {
			c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(int8(nn)))
		}
	}
}

// THUMB.18 Unconditional Branch
func (c *CPU) UnconditionalBranch(opcode uint16) {
	nn := opcode & 0x7FF
	c.Registers.Common[PC] = c.Registers.Common[PC] + 2*uint32(int32(uint32(nn)<<21)>>21)
}

// THUMB.19 long branch with link

func (c *CPU) LongBranchWithLinkUpper(opcode uint16) {
	nn := uint32(opcode & 0x7FF)
	// move sign bit into 31st bit, and use int32 >> 21 to extend it
	offset := int32(nn<<21) >> 21
	// << 11 puts it in position, << 1 multiplies it by 2
	c.Registers.Common[LR] = c.Registers.Common[PC] + uint32(offset)<<12
}

func (c *CPU) LongBranchWithLinkLower(opcode uint16) {
	nn := uint32(opcode & 0x7FF)
	// no need to sign extend since sign is at the upper half
	// lower does 2 operations:
	// Second Instruction - PC = LR + (nn SHL 1), and LR = PC+2 OR 1 (and BLX: T=0)
	// target is the addr to jump to
	target := c.Registers.Common[LR] + uint32(nn)<<1
	// Set LR with the return addr which is (PC - 2) | 1
	// PC is currently at (addr of curr instruction + 4) because of the fetch pipeline
	// The next instruction to execute will be curr instruction addr + 2, which is PC - 2
	c.Registers.Common[LR] = (c.Registers.Common[PC] - 2) | 1
	c.Registers.Common[PC] = target
}

// THUMB.17 software interrupt and breakpoint
func (c *CPU) SoftwareInterruptAndBreakpoint(opcode uint16) {
	op := (opcode >> 8) & 0xFF

	switch op {
	case 0b11011111:
		// store the return addr, it will be PC - 2
		returnAddr := c.Registers.Common[PC] - 2
		currCPSR := c.Registers.CPSR
		currMode, err := c.GetCurrentMode()
		if err != nil {
			panic("invalid CPU mode")
		}
		// switch to supervisor mode
		c.BankSwitch(currMode, SVC)
		c.Registers.Common[LR] = returnAddr
		c.Registers.SPSR[SPSR_svc] = uint32(currCPSR)
		// set but 0-4 of CPSR to 0x13 for SVC mode
		c.Registers.CPSR = (c.Registers.CPSR &^ 0x1F) | 0x13
		// set to ARM state
		c.Registers.SetCPSRBit(THUMB_CPSR, 0)
		// turn off IRQ
		c.Registers.SetCPSRBit(IRQ_CPSR, 1)
		// set to 0x08 which denotes SWI in the exception vector table, on GBA the table is in the BIOS
		c.Registers.Common[PC] = 0x08
	case 0b10111110:
		panic(fmt.Sprintf("BKPT undefined for ARMv4 at opcode=%x, pc=%x", opcode, c.Registers.Common[PC]))

	}
}
