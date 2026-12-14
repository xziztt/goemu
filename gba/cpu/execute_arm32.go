package cpu

import (
	"math/bits"
)

func (c *CPU) handleShift(value uint32, shift ShiftType, amount uint32) (uint32, uint32) {
	var res uint32
	var carryOut uint32

	switch shift {
	case LSL:
		res = value << amount
		carryOut = (value >> (32 - amount)) & 0x1
	// Logical shift right
	// LSR # 0 -> LSR#32
	case LSR:
		if amount == 0 {
			amount = 32
		}
		carryOut = (value >> (amount - 1)) & 0x1
		res = value >> amount
	// Arithmetic Shift Right, ASR#0 = ASR#32
	case ASR:
		if amount == 0 {
			amount = 32
		}
		res = uint32(int32(value) >> amount)
		carryOut = (value >> (amount - 1)) & 0x1
	// Rotate Right
	case ROR:
		// if shift is for 32, it is RRX which means rotate right with carry flag participating
		if amount == 0 {
			// shift everything by 1
			res = uint32(value >> 1)
			// if carry bit is set
			carry := (c.Registers.CPSR>>C)&0x1 == 1
			if carry {
				// set 31st bit of res as 1 (carry should rotate right)
				res = res | 0x80000000
			}
			carryOut = (value & 0x1)

		} else {
			// else do a normal shift to the right by amount
			res = bits.RotateLeft32(value, -int(amount))
			carryOut = (res >> 31) & 0x1

		}
	}
	return uint32(res), carryOut
}

// TODO: handle fetch decode loop for the next instruction after this is executed
// TODO: handle all cases where cond needs to be checked first
func (c *CPU) getCyclesForMul(rs uint32) uint32 {
	mask := uint32(0xFFFFFF00)
	cycles := uint32(0)
	for {
		checkBits := rs & mask
		if checkBits == 0 || checkBits == mask {
			break
		}
		mask = mask << 8
		cycles += 1
	}

	return cycles
}

func (c *CPU) Branch(opcode uint32) {
	// bit 24 - if 0 -> B, if 1 -> BL

	// if BL, store the return addr (PC - 4) inside LR
	if (opcode>>24)&1 == 1 {
		c.Registers.Common[LR] = c.Registers.Common[PC] - 4
	}

	// 23-0   nn - Signed Offset , step 4      (-32M..+32M in steps of 4)
	// This tells how many steps of 4 bytes should be taken to reach
	// store the last 24 bits which represent nn, which means there are nn * 4 bytes from the current PC to jump to
	// (PC + 8 + 4*nn basically)
	// ARM follows a decode -> fetch -> exec pipeline, so if current isntr is in execute phase, that means pc is at +8 already

	nn := (opcode & 0xFFFFFF)

	// opcode << 8 gives you last 24 bits, now right shift these by 8 bits as int32 to give you signed representation, left shift by 2 to multiple nn by 4 (>>8<<4 = >> 6)
	newLoc := uint32(int32(nn<<8) >> 6)
	c.Registers.Common[PC] = c.Registers.Common[PC] + newLoc
}

func (c *CPU) BranchExchange(opcode uint32) {
	// get bits 7-4 to check if BX, BXJ or BLX
	// Don't really need to check this since ARM7TDMI only supports BX
	// Adding in case need to reuse the code for somthing other than GBA

	opType := uint((opcode >> 4) & 0xF)
	// 3-0 denotes the value of Rn
	rn := opcode & 0xF

	switch opType {
	// BX requires 7-4 to be 0001b
	case 0x1:
		c.Registers.Common[PC] = c.Registers.Common[rn]
		// Check if we should switch to THUMB mode
		c.switchModes()
	}
}

func (c *CPU) Multiply(opcode uint32) {
	const (
		MUL   = 0b0000
		MLA   = 0b0001
		UMULL = 0b0100
		UMLAL = 0b0101
		SMULL = 0b0110
		SMLAL = 0b0111
	)

	set := ((opcode >> 20) & 0x1) != 0
	rd := (opcode >> 16) & 0xF
	rn := (opcode >> 12) & 0xF
	rs := (opcode >> 8) & 0xF
	rm := opcode & 0xF

	// get bits starting from 21-24

	instr := (opcode >> 21) & 0xF
	switch instr {
	case MUL, MLA:
		prod := c.Registers.Common[rm] * c.Registers.Common[rs]

		// if MLA add value from rn
		if instr == MLA {
			prod += c.Registers.Common[rn]
		}
		cycles := c.getCyclesForMul(c.Registers.Common[rs])
		c.Registers.Common[rd] = prod

		// ToDo calculate cycles and then update timings accordingly
		c.skip(cycles)

		// if set is 1, then set Zero Flag and the Sign Flag,
		if set {
			sign := ((prod >> 31) & 0x1)
			zero := uint32(0)
			if prod == 0 {
				zero = 1
			}
			// clear existing sign bits, set the sign bit using the value of "sign"
			c.Registers.SetCPSRBit(Z, zero)
			c.Registers.SetCPSRBit(N, sign)
		}

	case UMULL, UMLAL:
		prod := uint64(c.Registers.Common[rm]) * uint64(c.Registers.Common[rs])
		if instr == UMLAL {
			// if UMLAL, get first 32 bits from rdHI, get second 32 from rdLo and concat them
			prod += uint64(c.Registers.Common[rd])<<32 | uint64(c.Registers.Common[rn])
		}
		cycles := c.getCyclesForMul(c.Registers.Common[rs])
		c.skip(cycles)

		c.Registers.Common[rd] = uint32(prod >> 32)
		c.Registers.Common[rn] = uint32(prod)

		if set {
			sign := uint32(0)
			zero := uint32(0)
			if prod == 0 {
				zero = 1
			}
			if (prod>>63)&0x1 == 1 {
				sign = 1
			}
			c.Registers.SetCPSRBit(Z, zero)
			c.Registers.SetCPSRBit(N, sign)
		}
	case SMULL, SMLAL:
		prod := int64(int32(c.Registers.Common[rm])) * int64(int32(c.Registers.Common[rs]))
		if instr == SMLAL {
			prod += int64(c.Registers.Common[rd])<<32 | int64(c.Registers.Common[rn])
		}
		cycles := c.getCyclesForMul(c.Registers.Common[rs])

		c.Registers.Common[rd] = uint32(prod >> 32)
		c.Registers.Common[rn] = uint32(prod)

		c.skip(cycles)

		if set {
			zero := uint32(0)
			sign := uint32(0)
			if (prod>>63)&0x1 == 1 {
				sign = 1
			}
			if prod == 0 {
				zero = 1
			}
			c.Registers.SetCPSRBit(N, sign)
			c.Registers.SetCPSRBit(Z, zero)
		}
	}
}

func (c *CPU) SingleDataTransfer(opcode uint32) {
	const (
		LSL = iota
		LSR
		ASR
		ROR
	)

	var (
		sr   = opcode>>25&0x1 == 1
		pre  = opcode>>24&0x1 == 1
		up   = opcode>>23&0x1 == 1
		byte = opcode>>22&0x1 == 1
		wb   = opcode>>21&0x1 == 1 || !pre
		load = opcode>>20&0x1 == 1
		rn   = opcode >> 16 & 0xF
		rd   = opcode >> 12 & 0xF
		addr uint32
	)

	var offset uint32

	// if !sr, bits 11-0 contains the offset
	if !sr {
		offset = opcode & 0xFFF
	} else {
		// offset register number
		or := opcode & 0xF
		shiftType := (opcode >> 5) & 3
		shiftAmount := (opcode >> 7) & 31

		//   Zero Shift Amount (Shift Register by Immediate, with Immediate=0)
		//   LSL#0: No shift performed, ie. directly Op2=Rm, the C flag is NOT affected.
		//   LSR#0: Interpreted as LSR#32, ie. Op2 becomes zero, C becomes Bit 31 of Rm.
		//   ASR#0: Interpreted as ASR#32, ie. Op2 and C are filled by Bit 31 of Rm.
		//   ROR#0: Interpreted as RRX#1 (RCR), like ROR#1, but Op2 Bit 31 set to old C.

		switch shiftType {
		case LSL:
			offset = c.Registers.Common[or] << shiftAmount
		// Logical shift right
		case LSR:
			if shiftAmount == 0 {
				shiftAmount = 32
			}
			offset = c.Registers.Common[or] >> shiftAmount
		// Arithmetic Shift Right
		case ASR:
			if shiftAmount == 0 {
				shiftAmount = 32
			}
			offset = uint32(int32(c.Registers.Common[or]) >> shiftAmount)
		// Rotate Right
		case ROR:
			// if shift is for 32, it is RRX which means rotate right with carry flag participating
			if shiftAmount == 0 {
				// shift everything by 1
				offset = uint32(c.Registers.Common[or]) >> 1
				// if carry bit is set
				carry := c.Registers.GetCPSRBit(C)
				if carry == 1 {
					// set 31st bit of offset as 1 (carry should rotate right)
					offset = offset | 0x80000000
				}
			} else {
				// else do a normal shift to the right by shiftAmount
				offset = bits.RotateLeft32(c.Registers.Common[or], -int(shiftAmount))
			}
		}

	}

	// base address
	loc := c.Registers.Common[rn]

	if up {
		loc += offset
	} else {
		loc -= offset
	}

	// 1 -> PRE -> add offset before tansfer, 0 -> POST -> add offset after transfer
	// PRE means -> Access memory[current + offset], POST means -> Access memory[current], update address to current + offset

	if pre {
		addr = loc
	} else {
		addr = c.Registers.Common[rn]
	}

	// check the load bit, if load bit is 1, load from memory, else store
	if load {
		// Check byte bit, if byte bit is 1, then transfer 8 bit else 32 bit
		if byte {
			// Transfer 1 byte
			c.Registers.Common[rd] = uint32(c.Bus.Read8(addr))
		} else {
			// if transferring 32 bits, first read 32 bits from the addr
			// figure out how much to shift by so that the value at addr is LSB of the word aligned value
			val := uint32(c.Bus.Read32(addr))
			// val & 3 gives you the offset from word aligned addr (word aligned = divisible by 4)
			// << 3 converts it into bits (x << n = x * 2^n)
			rotateBy := (addr & 3) << 3
			c.Registers.Common[rd] = bits.RotateLeft32(val, -int(rotateBy))
		}
	} else {
		// store
		val := c.Registers.Common[rd]
		if byte {
			c.Bus.Write8(addr, uint8(val))
		} else {
			c.Bus.Write32(addr, val)
		}
	}

	// in pre indexed mode, the addr value is addr +- offset, so in case of wb, write it back directly
	// in case of post indexed mode, addr value is just the base address, so manually do a +- loc to the addr before write back
	if wb {
		if !pre {
			if up {
				c.Registers.Common[rn] = addr + offset
			} else {
				c.Registers.Common[rn] = addr - offset
			}
		} else {
			c.Registers.Common[rn] = addr
		}
	}
}

func (c *CPU) PSRTransfer(opcode uint32) {
	// MSR -> store into PSR, MRS -> load value from PSR into register
	isMsr := (opcode>>21)&0x1 == 1
	if isMsr {
		c.MSR(opcode)
	} else {
		c.MRS(opcode)
	}
}

func (c *CPU) MRS(opcode uint32) {
	spsr := (opcode>>22)&0x1 == 0x1
	rd := (opcode >> 12) & 0xF

	if spsr {
		cpuMode, err := c.GetCurrentMode()
		if err != nil {
			panic("invalid cpu mode")
		}
		if cpuMode == User || cpuMode == System {
			c.Registers.Common[rd] = uint32(c.Registers.CPSR)
			return
		}
		spsrPos := c.Registers.GetSPSRLoc(cpuMode)
		c.Registers.Common[rd] = c.Registers.SPSR[spsrPos]
	} else {
		c.Registers.Common[rd] = uint32(c.Registers.CPSR)
	}
}

func (c *CPU) MSR(opcode uint32) {
	var value uint32
	r := (opcode >> 22) & 0x1
	immediate := (opcode >> 25) & 0x1
	// r-> 1 = SPSR else CPSR
	// Get mode of the CPU
	// in case of MSR and CPSR combination,
	// 1. we get the current mode of the CPU
	// 2. Read the data in from the source register or immediate addr
	// 3. Write the data into the corresponding index of SPSR (depending on current mode)

	writeMask := uint32(0)
	// bits 16-19 denotes what mask to apply during writes

	// write only the control field
	if (opcode>>16)&0x1 == 1 {
		writeMask |= 0x000000FF
	}

	// write only the flag bits 24-31
	if (opcode>>19)&0x1 == 1 {
		writeMask |= 0xFF000000
	}

	// if immediate the direct value to write will be at 0-8
	if immediate == 1 {
		rotate := ((opcode >> 8) & 0xF) * 2 // Rotate happen in steps of 2 bits
		imm := (opcode & 0xFF)
		// rotate value right
		value = bits.RotateLeft32(imm, -int(rotate))
		// apply mask and write into SPSR loc
		// select all bits other bits than the masked ones, clear out the write masked bits, write only into the cleared bits
	} else {
		rs := opcode & 0xF
		value = c.Registers.Common[rs]
	}
	cpuMode, err := c.GetCurrentMode()
	if err != nil {
		panic("invalid cpu mode")
	}

	if r == 1 {
		// get current CPU mode
		spsrLoc := c.Registers.GetSPSRLoc(cpuMode)
		c.Registers.SPSR[spsrLoc] = (c.Registers.SPSR[spsrLoc] &^ writeMask) | (value & writeMask)
	} else {
		// clear out the T bit, do not allow MSR to change cpu modes

		writeMask &^= (1 << 5)
		c.Registers.CPSR = CPSR(uint32(c.Registers.CPSR&^CPSR(writeMask)) | uint32(value&writeMask))
		if (opcode>>16)&0x1 == 1 {
			newMode := CPUModes((value & writeMask) & 0x1F)
			c.BankSwitch(cpuMode, newMode)
		}
	}
}

func (c *CPU) HalfWord(opcode uint32) {
	const (
		STRH  = 1
		LDRH  = 1
		LDRSB = 2
		LDRSH = 3
	)

	var (
		pre       = opcode >> 24 & 0x1
		up        = opcode >> 23 & 0x1
		imm       = opcode >> 22 & 0x1
		wb        = opcode >> 21 & 0x1
		load      = opcode >> 20 & 0x1
		rn        = opcode >> 16 & 0xF
		rd        = opcode >> 12 & 0xF
		operation = (opcode >> 5) & 0x11
		base      = c.Registers.Common[rn]
		loc       uint32
	)

	var offset uint32
	// if imm flag is set, directly read from bits 0-3 (lower) and 8-11 (upper)
	if imm == 0 {
		offset = (opcode & 0xF) | (((opcode >> 8) & 0xF) << 4)
	} else {
		// Read from offset register
		offset = c.Registers.Common[opcode&0xF]
	}

	// if up, add to base else subtract offset from base
	if up == 1 {
		base += offset
	} else {
		base -= offset
	}

	// pre = 1 -> offset before transfer else before
	if pre == 1 {
		loc = base
	} else {
		loc = c.Registers.Common[rn]
	}

	// Check if store
	if load != 1 {
		switch operation {
		// STRH -> load from Rd store into Rn + offset (if applicable)
		case STRH:
			c.Bus.Write16(loc, uint16(c.Registers.Common[rd]))
		}
	} else {
		switch operation {
		// LDRH Rd, [Rn] -> load the value at address stored in Rn into Rd
		case LDRH:
			// if addr is odd, then ARM7TDMI reads the value and then does a ROR by 8 bits
			if loc&0x1 == 1 {
				val := bits.RotateLeft32(uint32(c.Bus.Read16(loc)), int(-8))
				c.Registers.Common[rd] = val
			}
		// For LDSRB, we take the signed 8 bit value and extend it to 32 bit then store into Rd
		// signed integers are represented in 2s complement form
		case LDRSB:
			val := c.Bus.Read8(loc)
			c.Registers.Common[rd] = uint32(int32(int8(val)))
		// Load 16 bit, sign extend to 32 bit and load into rd
		case LDRSH:
			val := c.Bus.Read16(loc)
			c.Registers.Common[rd] = uint32(int32(int16(val)))
		}
	}

	// write back calculated addr into rn
	if wb == 1 || pre != 1 {
		c.Registers.Common[rn] = loc
	}
}

// LDM -> Load a block of memory into registers provided in the list (32 bit each), STM -> Store value from list of registers into memory
func (c *CPU) Block(opcode uint32) {
	var (
		rn        = (opcode >> 16) & 0xF
		registers = (opcode & 0xFFFF)
		load      = (opcode >> 20) & 0x1
		wb        = (opcode >> 21) & 0x1
		// PSR       = (opcode >> 22) & 0x1
		up  = (opcode >> 23) & 0x1 // U = 1 -> addr moves forward (+4) else backwards (-4)
		pre = (opcode >> 24) & 0x1 // P = 1 -> block addr starts + or -4 from base addr (depending on value of up)
	)
	ones := bits.OnesCount16(uint16(registers))
	base := c.Registers.Common[rn]
	var startAddr uint32

	// find starting addr offset, calc by number of bits in register mask * 4 bytes block
	offset := uint32(ones * 4)
	// pre = 1 -> BA is always excluded
	if pre == 0x1 {
		switch up {
		// DA (Decrement After) -> do not include BA in operation
		case 0x0:
			startAddr = base - offset
		case 0x1:
			// IB (Incement Before) -> Does not include BA in the operation, start from BA + 4
			startAddr = base + 4

		}
	} else {
		// pre = 0 -> always include BA
		switch up {
		// Decrement Before
		case 0x0:
			startAddr = base - offset + 4
		// Increment After
		case 0x1:
			startAddr = base
		}
	}

	// TODO: Handle cases where PSR bit = 1
	if load == 1 {
		for i := 0; i < 16; i += 1 {
			// check if bit is set, if yes load value into register from addr
			if registers&0x1 == 1 {
				c.Registers.Common[i] = c.Bus.Read32(startAddr)
				startAddr += 4
			}
			registers = registers >> 1
		}
	} else {
		for i := 0; i < 16; i += 1 {
			if registers&0x1 == 1 {
				c.Bus.Write32(startAddr, c.Registers.Common[i])
				startAddr += 4
			}
			registers = registers >> 1
		}
	}

	// handle write back to base register, if wb = 1, update base register with the end of the block addr
	// Incrmement of decrement BA with the amount of bytes transferred and store it into base register
	// value of pre doesn't matter here, as pre is only responsible for determining which location to access relative to the BP
	// wb is resposilbe for calculating the new BP itself
	if wb == 1 {
		switch up {
		case 0x0:
			c.Registers.Common[rn] = base - offset
		case 0x1:
			c.Registers.Common[rn] = base + offset
		}
	}
}

func (c *CPU) SingleDataSwap(opcode uint32) {
	var (
		rm   = opcode & 0xF
		rd   = (opcode >> 12) & 0xF
		rn   = (opcode >> 16) & 0xF
		byte = (opcode >> 22) & 0x1
		val  uint32
	)
	base := c.Registers.Common[rn]
	sourceVal := c.Registers.Common[rm]
	if byte == 0x1 {
		val = uint32(c.Bus.Read8(base))
		c.Bus.Write8(base, uint8(sourceVal))
		c.Registers.Common[rd] = val
	} else {
		val = c.Bus.Read32(base)
		c.Bus.Write32(base, sourceVal)
		c.Registers.Common[rd] = val
	}
}

func (c *CPU) DataProcessing(opcode uint32) {
	var (
		nn              = opcode & 0xFF       // if immediate
		is              = (opcode >> 8) & 0xF // if immediate
		rm              = (opcode & 0xF)
		shiftByRegister = (opcode >> 4) & 0x1
		shift           = (opcode >> 5) & 0x3
		rs              = (opcode >> 8) & 0xF
		immShiftAmount  = (opcode >> 7) & 0x1F
		rd              = (opcode >> 12) & 0xF
		rn              = (opcode >> 16) & 0xF
		s               = (opcode >> 20) & 0x1
		op              = (opcode >> 21) & 0xF
		imm             = (opcode >> 25) & 0x1
		op2             uint32
		carryOut        uint32
		shiftAmount     uint8
	)

	if imm == 1 {
		// if imm = 1, ROR applied based on bits 8-11
		op2 = nn
		rotate := is
		op2 = bits.RotateLeft32(uint32(op2), -int(rotate))
	} else {
		// if imm = 0, apply roatate based on 11-4 bits
		// if imm = 0, we also need to check bit 4 to see if shift amount is an immediate val or in a reg
		if shiftByRegister == 1 {
			shiftAmount = uint8(c.Registers.Common[rs])
		} else {
			shiftAmount -= uint8(immShiftAmount)
		}
		op2 = uint32(uint8(c.Registers.Common[rm]))
		op2, carryOut = c.handleShift(uint32(op2), ShiftType(uint32(shift)), immShiftAmount)
	}

	switch op {
	case 0x0:
		c.Registers.Common[rd] = c.Registers.Common[rn] & op
	case 0x1:
		c.Registers.Common[rd] = c.Registers.Common[rn] ^ op
	case 0x2:
		c.Registers.Common[rd] = c.Registers.Common[rn] - op
	case 0x3:
		c.Registers.Common[rd] = op - c.Registers.Common[rn]
	case 0x4:
		c.Registers.Common[rd] = c.Registers.Common[rn] + op
	case 0x5:
		c.Registers.Common[rd] = c.Registers.Common[rn] + op + uint32((c.Registers.CPSR>>29)&0x1)
	case 0x6:
		// Carry flag = 1 -> No borrow, else borrow
		c.Registers.Common[rd] = c.Registers.Common[rn] + op + uint32((c.Registers.CPSR>>29)&0x1) - 1
	case 0x7:
		c.Registers.Common[rd] = op - c.Registers.Common[rn] + uint32((c.Registers.CPSR>>29)&0x1) - 1
	case 0x8:
		res := c.Registers.Common[rn] & uint32(op2)
		c.Registers.Common[rd] = res
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(res>>31) << N)
		c.Registers.CPSR = CPSR((res >> 31) & 0x1)
		if res == 0 {
			c.Registers.CPSR &^= 1 << Z
		} else {
			c.Registers.CPSR |= 1 << Z
		}
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
	case 0x9:
		res := c.Registers.Common[rn] & uint32(op2)
		c.Registers.Common[rd] = res
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(res>>31) << N)
		c.Registers.CPSR = CPSR((res >> 31) & 0x1)
		if res == 0 {
			c.Registers.CPSR &^= (1 << Z)
		} else {
			c.Registers.CPSR |= (1 << Z)
		}
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
	// CMP -> Compare and update CPSR flags
	case 0xA:
		// C = 1 -> no borrow needed (if rn >= op2)
		res := int32(c.Registers.Common[rn] - uint32(op2))
		c.Registers.Common[rd] = uint32(res)
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(res>>31) << N)
		if res >= 0 {
			c.Registers.CPSR |= (1 << C)
		} else {
			c.Registers.CPSR &^= (1 << C)
		}
		if res == 0 {
			c.Registers.CPSR |= (1 << Z)
		} else {
			c.Registers.CPSR &^= (1 << Z)
		}
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
	// CMN -> Same as CMP except operation is +
	case 0xB:
		val := uint64(c.Registers.Common[rn]) + uint64(op2)
		res := uint32(val)
		c.Registers.Common[rd] = res
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(res>>31) << N)
		if val>>32 == 0x1 {
			c.Registers.CPSR |= (1 << C)
		} else {
			c.Registers.CPSR &^= (1 << C)
		}
		if res == 0 {
			c.Registers.CPSR |= (1 << Z)
		} else {
			c.Registers.CPSR &^= (1 << Z)
		}
		c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
	// ORR -> bitwise logical or between rn and op2, result stored in Rd
	case 0xC:
		res := c.Registers.Common[rn] | uint32(op2)
		c.Registers.Common[rd] = res
		if s == 1 {
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
			if res == 0 {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (1 << Z))
			} else {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (0 << Z))
			}
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(res>>31) << N)
		}
	// MOV -> move op2 into rd
	case 0xD:
		c.Registers.Common[rd] = uint32(op2)
		if s == 1 {
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
			if c.Registers.Common[rd] == 0 {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (1 << Z))
			} else {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (0 << Z))
			}
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(c.Registers.Common[rd]>>31) << N)
		}
	// Bit clear -> Rd = Rn and NOT op2
	case 0xE:
		res := c.Registers.Common[rn] &^ uint32(op2)
		c.Registers.Common[rd] = res
		if s == 1 {
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
			if c.Registers.Common[rd] == 0 {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (1 << Z))
			} else {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (0 << Z))
			}
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(c.Registers.Common[rd]>>31) << N)
		}
	// MVN -> Rd = not op2
	case 0xF:
		res := ^uint32(op2)
		c.Registers.Common[rd] = res
		if s == 1 {
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << C)) | (CPSR(carryOut) << C)
			if c.Registers.Common[rd] == 0 {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (1 << Z))
			} else {
				c.Registers.CPSR = (c.Registers.CPSR&^(1<<Z) | (0 << Z))
			}
			c.Registers.CPSR = (c.Registers.CPSR &^ (1 << N)) | (CPSR(c.Registers.Common[rd]>>31) << N)
		}
	}
}
