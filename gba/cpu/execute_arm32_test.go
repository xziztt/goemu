package cpu

import "testing"

const (
	armInstrAddr = uint32(0x08000100)

	armLSL = uint32(0)
	armLSR = uint32(1)
	armASR = uint32(2)
	armROR = uint32(3)

	armN = uint32(0b1000)
	armZ = uint32(0b0100)
	armC = uint32(0b0010)
	armV = uint32(0b0001)
)

func newARMTestCPU(cpsr CPSR) *CPU {
	memory := &Memory{
		EWRam: make([]byte, 256*1024),
		IWRam: make([]byte, 32*1024),
	}

	c := &CPU{
		Memory:    memory,
		Registers: &Registers{},
		Bus:       NewBus(memory),
	}

	for i := range c.Registers.Common {
		c.Registers.Common[i] = 0xA0000000 + uint32(i)
	}
	c.Registers.Common[15] = armInstrAddr + 8
	c.Registers.CPSR = cpsr

	return c
}

func armCPSR(mode, nzcv uint32) CPSR {
	return CPSR(mode | nzcv<<28)
}

func armCheckRegisters(t *testing.T, reason string, opcode uint32, got, want [16]uint32) {
	t.Helper()
	for i := range want {
		if got[i] != want[i] {
			t.Errorf(
				"Reason: %s\nRegister R%d mismatch (opcode=%#010x)\nExpected: %#010x\nGot:      %#010x",
				reason, i, opcode, want[i], got[i],
			)
		}
	}
}

func armCheckCPSR(t *testing.T, reason string, opcode uint32, got, want CPSR) {
	t.Helper()
	if got != want {
		t.Errorf(
			"Reason: %s\nCPSR mismatch (opcode=%#010x)\nExpected: %#010x\nGot:      %#010x",
			reason, opcode, uint32(want), uint32(got),
		)
	}
}

func armCheckMemory(t *testing.T, reason string, opcode uint32, c *CPU, addr, want uint32) {
	t.Helper()
	if got := c.Bus.Read32(addr); got != want {
		t.Errorf(
			"Reason: %s\nMemory mismatch at %#010x (opcode=%#010x)\nExpected: %#010x\nGot:      %#010x",
			reason, addr, opcode, want, got,
		)
	}
}

func armDP(i, op, s, rn, rd, op2 uint32) uint32 {
	return 0xE0000000 | i<<25 | op<<21 | s<<20 | rn<<16 | rd<<12 | op2
}

func armShiftImm(rm, typ, amount uint32) uint32 {
	return amount<<7 | typ<<5 | rm
}

func armShiftReg(rm, typ, rs uint32) uint32 {
	return rs<<8 | typ<<5 | 1<<4 | rm
}

func armImm(imm, rot uint32) uint32 {
	return rot<<8 | imm
}

func armMul(instr, s, rd, rn, rs, rm uint32) uint32 {
	return 0xE0000090 | instr<<21 | s<<20 | rd<<16 | rn<<12 | rs<<8 | rm
}

func armSDT(i, p, u, b, w, l, rn, rd, offset uint32) uint32 {
	return 0xE4000000 | i<<25 | p<<24 | u<<23 | b<<22 | w<<21 | l<<20 | rn<<16 | rd<<12 | offset
}

func armHW(p, u, i, w, l, rn, rd, sh, offset uint32) uint32 {
	return 0xE0000090 | p<<24 | u<<23 | i<<22 | w<<21 | l<<20 | rn<<16 | rd<<12 | ((offset>>4)&0xF)<<8 | sh<<5 | (offset & 0xF)
}

func armBlock(p, u, w, l, rn, rlist uint32) uint32 {
	return 0xE8000000 | p<<24 | u<<23 | w<<21 | l<<20 | rn<<16 | rlist
}

func armSWP(b, rn, rd, rm uint32) uint32 {
	return 0xE1000090 | b<<22 | rn<<16 | rd<<12 | rm
}

func TestHandleShift(t *testing.T) {
	tests := []struct {
		name       string
		shift      ShiftType
		value      uint32
		amount     uint32
		carryIn    uint32
		wantRes    uint32
		wantCarry  uint32
		checkCarry bool
	}{
		{"LSL #4 keeps all 32 bits", LSL, 0x10000001, 4, 0, 0x00000010, 1, true},
		{"LSL #1 shifts bit 31 into carry", LSL, 0x80000000, 1, 0, 0x00000000, 1, true},
		{"LSL #0 leaves value unchanged", LSL, 0x12345678, 0, 1, 0x12345678, 0, false},
		{"LSR #4", LSR, 0x0000001F, 4, 0, 0x00000001, 1, true},
		{"LSR #4 of a large value", LSR, 0x12345678, 4, 0, 0x01234567, 1, true},
		{"LSR #0 means LSR #32 with bit 31 set", LSR, 0x80000000, 0, 0, 0x00000000, 1, true},
		{"LSR #0 means LSR #32 with bit 31 clear", LSR, 0x7FFFFFFF, 0, 1, 0x00000000, 0, true},
		{"ASR #4 copies the sign bit", ASR, 0x80000018, 4, 0, 0xF8000001, 1, true},
		{"ASR #4 of a positive value", ASR, 0x12345678, 4, 0, 0x01234567, 1, true},
		{"ASR #0 means ASR #32 for a negative value", ASR, 0x80000000, 0, 0, 0xFFFFFFFF, 1, true},
		{"ASR #0 means ASR #32 for a positive value", ASR, 0x7FFFFFFF, 0, 1, 0x00000000, 0, true},
		{"ROR #8", ROR, 0x12345678, 8, 1, 0x78123456, 0, true},
		{"ROR #4 sets carry from new bit 31", ROR, 0x1234567F, 4, 0, 0xF1234567, 1, true},
		{"ROR #0 is RRX with carry set", ROR, 0x00000002, 0, 1, 0x80000001, 0, true},
		{"ROR #0 is RRX with carry clear", ROR, 0x00000003, 0, 0, 0x00000001, 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newARMTestCPU(armCPSR(0x1F, tt.carryIn<<1))

			res, carry := c.handleShift(tt.value, tt.shift, tt.amount, 0)

			if uint32(res) != tt.wantRes {
				t.Errorf(
					"Reason: %s\nResult mismatch (value=%#010x, amount=%d)\nExpected: %#010x\nGot:      %#010x",
					tt.name, tt.value, tt.amount, tt.wantRes, uint32(res),
				)
			}

			if tt.checkCarry && uint32(carry) != tt.wantCarry {
				t.Errorf(
					"Reason: %s\nCarry mismatch (value=%#010x, amount=%d)\nExpected: %d\nGot:      %d",
					tt.name, tt.value, tt.amount, tt.wantCarry, uint32(carry),
				)
			}
		})
	}
}

func TestBranch(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint32
		wantPC uint32
		link   bool
		wantLR uint32
	}{
		{"B offset zero branches to $+8", 0xEA000000, 0x08000108, false, 0},
		{"B forward one word", 0xEA000001, 0x0800010C, false, 0},
		{"B backward one word", 0xEAFFFFFF, 0x08000104, false, 0},
		{"B to itself", 0xEAFFFFFE, 0x08000100, false, 0},
		{"B maximum forward", 0xEA7FFFFF, 0x0A000104, false, 0},
		{"B maximum backward", 0xEA800000, 0x06000108, false, 0},
		{"BL sets LR to the next instruction", 0xEB000002, 0x08000110, true, 0x08000104},
		{"BL backward", 0xEBFFFFFE, 0x08000100, true, 0x08000104},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := armCPSR(0x1F, armZ|armC)
			c := newARMTestCPU(initial)

			want := c.Registers.Common
			want[15] = tt.wantPC
			if tt.link {
				want[14] = tt.wantLR
			}

			c.Branch(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, initial)
		})
	}
}

func TestBranchExchange(t *testing.T) {
	tests := []struct {
		name   string
		rn     uint32
		value  uint32
		wantPC uint32
		wantT  uint32
	}{
		{"BX to THUMB clears bit 0 and sets T", 0, 0x08000201, 0x08000200, 1},
		{"BX to ARM keeps ARM state", 0, 0x03000000, 0x03000000, 0},
		{"BX to ARM word-aligns the target", 0, 0x03000002, 0x03000000, 0},
		{"BX LR returns to THUMB", 14, 0x08000205, 0x08000204, 1},
		{"BX uses a high register", 9, 0x08000301, 0x08000300, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newARMTestCPU(armCPSR(0x1F, 0))
			c.Registers.Common[tt.rn] = tt.value

			want := c.Registers.Common
			want[15] = tt.wantPC

			opcode := uint32(0xE12FFF10) | tt.rn
			c.BranchExchange(opcode)

			armCheckRegisters(t, tt.name, opcode, c.Registers.Common, want)
			armCheckCPSR(t, tt.name, opcode, c.Registers.CPSR, CPSR(0x1F|tt.wantT<<5))
		})
	}
}

func TestMultiply(t *testing.T) {
	const nzvMask = armN | armZ | armV

	tests := []struct {
		name     string
		opcode   uint32
		regs     map[int]uint32
		in       uint32
		wantRegs map[int]uint32
		out      uint32
	}{
		{"MUL", armMul(0, 0, 0, 3, 2, 1), map[int]uint32{1: 6, 2: 7}, armN | armZ | armC | armV, map[int]uint32{0: 42}, armN | armZ | armC | armV},
		{"MUL keeps the low 32 bits", armMul(0, 0, 0, 3, 2, 1), map[int]uint32{1: 0x10000, 2: 0x10001}, 0, map[int]uint32{0: 0x00010000}, 0},
		{"MULS zero sets Z and keeps V", armMul(0, 1, 0, 3, 2, 1), map[int]uint32{1: 0x80000000, 2: 2}, armN | armV, map[int]uint32{0: 0}, armZ | armV},
		{"MULS negative sets N", armMul(0, 1, 0, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFF, 2: 2}, armZ, map[int]uint32{0: 0xFFFFFFFE}, armN},
		{"MLA adds the accumulator", armMul(1, 0, 0, 3, 2, 1), map[int]uint32{1: 6, 2: 7, 3: 100}, 0, map[int]uint32{0: 142}, 0},
		{"UMULL", armMul(4, 0, 4, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFF, 2: 0xFFFFFFFF}, 0, map[int]uint32{4: 0xFFFFFFFE, 3: 0x00000001}, 0},
		{"UMULLS sets N from bit 63", armMul(4, 1, 4, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFF, 2: 0xFFFFFFFF}, 0, map[int]uint32{4: 0xFFFFFFFE, 3: 0x00000001}, armN},
		{"UMULLS zero sets Z", armMul(4, 1, 4, 3, 2, 1), map[int]uint32{1: 0, 2: 5}, armN, map[int]uint32{4: 0, 3: 0}, armZ},
		{"UMLAL adds the 64-bit accumulator", armMul(5, 0, 4, 3, 2, 1), map[int]uint32{1: 2, 2: 3, 4: 1, 3: 0xFFFFFFFF}, 0, map[int]uint32{4: 2, 3: 5}, 0},
		{"SMULL sign-extends operands", armMul(6, 0, 4, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFE, 2: 3}, 0, map[int]uint32{4: 0xFFFFFFFF, 3: 0xFFFFFFFA}, 0},
		{"SMULL negative times negative", armMul(6, 0, 4, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFF, 2: 0xFFFFFFFF}, 0, map[int]uint32{4: 0, 3: 1}, 0},
		{"SMLALS result zero sets Z", armMul(7, 1, 4, 3, 2, 1), map[int]uint32{1: 0xFFFFFFFF, 2: 1, 4: 0, 3: 1}, armN, map[int]uint32{4: 0, 3: 0}, armZ},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newARMTestCPU(armCPSR(0x1F, tt.in))
			for r, v := range tt.regs {
				c.Registers.Common[r] = v
			}

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.Multiply(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)

			got := uint32(c.Registers.CPSR)
			if (got>>28)&nzvMask != tt.out&nzvMask || got&0x0FFFFFFF != 0x1F {
				t.Errorf(
					"Reason: %s\nCPSR mismatch in N, Z, V or mode (opcode=%#010x)\nExpected NZ_V: %04b\nGot:           %04b (full CPSR %#010x)",
					tt.name, tt.opcode, tt.out&nzvMask, (got>>28)&nzvMask, got,
				)
			}
		})
	}
}

func TestSingleDataTransfer(t *testing.T) {
	const base = uint32(0x02000100)

	tests := []struct {
		name     string
		opcode   uint32
		regs     map[int]uint32
		in       uint32
		memory   map[uint32]uint32
		wantRegs map[int]uint32
		wantMem  map[uint32]uint32
	}{
		{"LDR pre-indexed up", armSDT(0, 1, 1, 0, 0, 1, 1, 0, 4), nil, 0, map[uint32]uint32{0x02000104: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR pre-indexed down", armSDT(0, 1, 0, 0, 0, 1, 1, 0, 4), nil, 0, map[uint32]uint32{0x020000FC: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR pre-indexed with write-back", armSDT(0, 1, 1, 0, 1, 1, 1, 0, 4), nil, 0, map[uint32]uint32{0x02000104: 0x12345678}, map[int]uint32{0: 0x12345678, 1: 0x02000104}, nil},
		{"LDR post-indexed up writes back", armSDT(0, 0, 1, 0, 0, 1, 1, 0, 4), nil, 0, map[uint32]uint32{0x02000100: 0x12345678}, map[int]uint32{0: 0x12345678, 1: 0x02000104}, nil},
		{"LDR post-indexed down writes back", armSDT(0, 0, 0, 0, 0, 1, 1, 0, 4), nil, 0, map[uint32]uint32{0x02000100: 0x12345678}, map[int]uint32{0: 0x12345678, 1: 0x020000FC}, nil},
		{"LDR misaligned rotates", armSDT(0, 1, 1, 0, 0, 1, 1, 0, 1), nil, 0, map[uint32]uint32{0x02000100: 0x12345678}, map[int]uint32{0: 0x78123456}, nil},
		{"LDRB zero-extends one byte", armSDT(0, 1, 1, 1, 0, 1, 1, 0, 3), nil, 0, map[uint32]uint32{0x02000100: 0x82345678}, map[int]uint32{0: 0x00000082}, nil},
		{"STR stores a word", armSDT(0, 1, 1, 0, 0, 0, 1, 0, 4), nil, 0, nil, nil, map[uint32]uint32{0x02000104: 0xDEADBEEF}},
		{"STRB stores the low byte only", armSDT(0, 1, 1, 1, 0, 0, 1, 0, 5), nil, 0, nil, nil, map[uint32]uint32{0x02000104: 0xAABBEFDD}},
		{"STR post-indexed writes back", armSDT(0, 0, 1, 0, 0, 0, 1, 0, 8), nil, 0, nil, map[int]uint32{1: 0x02000108}, map[uint32]uint32{0x02000100: 0xDEADBEEF}},
		{"LDR register offset LSL #2", armSDT(1, 1, 1, 0, 0, 1, 1, 0, armShiftImm(2, armLSL, 2)), map[int]uint32{2: 2}, 0, map[uint32]uint32{0x02000108: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR register offset LSR #32 (encoded #0)", armSDT(1, 1, 1, 0, 0, 1, 1, 0, armShiftImm(2, armLSR, 0)), map[int]uint32{2: 0x80000000}, 0, map[uint32]uint32{0x02000100: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR register offset RRX with carry set", armSDT(1, 1, 1, 0, 0, 1, 1, 0, armShiftImm(2, armROR, 0)), map[int]uint32{1: 0x82000100, 2: 0}, armC, map[uint32]uint32{0x02000100: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR register offset RRX with carry clear", armSDT(1, 1, 1, 0, 0, 1, 1, 0, armShiftImm(2, armROR, 0)), map[int]uint32{2: 8}, 0, map[uint32]uint32{0x02000104: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
		{"LDR register offset down", armSDT(1, 1, 0, 0, 0, 1, 1, 0, armShiftImm(2, armLSL, 0)), map[int]uint32{2: 4}, 0, map[uint32]uint32{0x020000FC: 0x12345678}, map[int]uint32{0: 0x12345678}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := armCPSR(0x1F, tt.in)
			c := newARMTestCPU(initial)
			c.Registers.Common[0] = 0xDEADBEEF
			c.Registers.Common[1] = base
			for r, v := range tt.regs {
				c.Registers.Common[r] = v
			}

			for addr := uint32(0x020000E0); addr <= 0x02000120; addr += 4 {
				c.Bus.Write32(addr, 0xAABBCCDD)
			}
			for addr, v := range tt.memory {
				c.Bus.Write32(addr, v)
			}

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.SingleDataTransfer(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			for addr, v := range tt.wantMem {
				armCheckMemory(t, tt.name, tt.opcode, c, addr, v)
			}
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, initial)
		})
	}
}

func TestPSRTransfer(t *testing.T) {
	const (
		initialCPSR = CPSR(0xA0000013)
		initialSPSR = uint32(0x6000001F)
	)

	tests := []struct {
		name     string
		opcode   uint32
		regs     map[int]uint32
		wantRegs map[int]uint32
		wantCPSR CPSR
		wantSPSR uint32
	}{
		{"MRS reads CPSR", 0xE10F0000, nil, map[int]uint32{0: 0xA0000013}, initialCPSR, initialSPSR},
		{"MRS reads SPSR of the current mode", 0xE14F0000, nil, map[int]uint32{0: initialSPSR}, initialCPSR, initialSPSR},
		{"MSR CPSR_f writes only the flags", 0xE128F000, map[int]uint32{0: 0xF00000FF}, nil, CPSR(0xF0000013), initialSPSR},
		{"MSR CPSR_f with rotated immediate", 0xE328F000 | armImm(0xF0, 4), nil, nil, CPSR(0xF0000013), initialSPSR},
		{"MSR SPSR_fc writes flags and control", 0xE169F000, map[int]uint32{0: 0x2000001F}, nil, initialCPSR, 0x2000001F},
		{"MSR SPSR_c writes only the control byte", 0xE161F000, map[int]uint32{0: 0x000000D2}, nil, initialCPSR, 0x600000D2},
		{"MSR CPSR_c cannot change the T bit", 0xE121F000, map[int]uint32{0: 0x00000033}, nil, initialCPSR, initialSPSR},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newARMTestCPU(initialCPSR)
			c.Registers.SPSR[SPSR_svc] = initialSPSR
			for r, v := range tt.regs {
				c.Registers.Common[r] = v
			}

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.PSRTransfer(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, tt.wantCPSR)
			if got := c.Registers.SPSR[SPSR_svc]; got != tt.wantSPSR {
				t.Errorf(
					"Reason: %s\nSPSR_svc mismatch (opcode=%#010x)\nExpected: %#010x\nGot:      %#010x",
					tt.name, tt.opcode, tt.wantSPSR, got,
				)
			}
		})
	}

	t.Run("MSR CPSR_c mode change switches register bank", func(t *testing.T) {
		c := newARMTestCPU(initialCPSR)
		c.Registers.SPSR[SPSR_svc] = initialSPSR
		c.Registers.IRQ = IRQRegisters([]uint32{0x03007FA0, 0x0BADF00D})
		c.Registers.Common[0] = 0x00000092

		oldR13 := c.Registers.Common[13]
		oldR14 := c.Registers.Common[14]

		want := c.Registers.Common
		want[13] = 0x03007FA0
		want[14] = 0x0BADF00D

		opcode := uint32(0xE121F000)
		c.PSRTransfer(opcode)

		reason := "Changing the mode from SVC to IRQ should swap in R13_irq and R14_irq"
		armCheckRegisters(t, reason, opcode, c.Registers.Common, want)
		armCheckCPSR(t, reason, opcode, c.Registers.CPSR, CPSR(0xA0000092))

		if c.Registers.SVC[0] != oldR13 || c.Registers.SVC[1] != oldR14 {
			t.Errorf(
				"Reason: The old SVC R13/R14 should be saved in the SVC bank\nExpected: %#010x, %#010x\nGot:      %#010x, %#010x",
				oldR13, oldR14, c.Registers.SVC[0], c.Registers.SVC[1],
			)
		}
	})
}

func TestHalfWord(t *testing.T) {
	const (
		base = uint32(0x02000100)
		shH  = uint32(1)
		shSB = uint32(2)
		shSH = uint32(3)
	)

	tests := []struct {
		name     string
		opcode   uint32
		regs     map[int]uint32
		wantRegs map[int]uint32
		wantMem  map[uint32]uint32
	}{
		{"LDRH aligned offset 0", armHW(1, 1, 1, 0, 1, 1, 0, shH, 0), nil, map[int]uint32{0: 0x00001234}, nil},
		{"LDRH offset 2", armHW(1, 1, 1, 0, 1, 1, 0, shH, 2), nil, map[int]uint32{0: 0x0000ABCD}, nil},
		{"LDRH odd address rotates", armHW(1, 1, 1, 0, 1, 1, 0, shH, 1), nil, map[int]uint32{0: 0x00003412}, nil},
		{"LDRSB sign-extends a negative byte", armHW(1, 1, 1, 0, 1, 1, 0, shSB, 3), nil, map[int]uint32{0: 0xFFFFFFAB}, nil},
		{"LDRSB positive byte", armHW(1, 1, 1, 0, 1, 1, 0, shSB, 0), nil, map[int]uint32{0: 0x00000034}, nil},
		{"LDRSH sign-extends a negative halfword", armHW(1, 1, 1, 0, 1, 1, 0, shSH, 2), nil, map[int]uint32{0: 0xFFFFABCD}, nil},
		{"LDRSH positive halfword", armHW(1, 1, 1, 0, 1, 1, 0, shSH, 0), nil, map[int]uint32{0: 0x00001234}, nil},
		{"LDRSH odd address loads a signed byte", armHW(1, 1, 1, 0, 1, 1, 0, shSH, 3), nil, map[int]uint32{0: 0xFFFFFFAB}, nil},
		{"STRH stores the low halfword", armHW(1, 1, 1, 0, 0, 1, 0, shH, 2), nil, nil, map[uint32]uint32{0x02000100: 0xBEEF1234}},
		{"STRH odd address aligns down", armHW(1, 1, 1, 0, 0, 1, 0, shH, 1), nil, nil, map[uint32]uint32{0x02000100: 0xABCDBEEF}},
		{"LDRH register offset", armHW(1, 1, 0, 0, 1, 1, 0, shH, 2), map[int]uint32{2: 2}, map[int]uint32{0: 0x0000ABCD}, nil},
		{"LDRH down offset", armHW(1, 0, 1, 0, 1, 1, 0, shH, 2), nil, map[int]uint32{0: 0x00005566}, nil},
		{"LDRH pre-indexed with write-back", armHW(1, 1, 1, 1, 1, 1, 0, shH, 2), nil, map[int]uint32{0: 0x0000ABCD, 1: 0x02000102}, nil},
		{"LDRH post-indexed writes back", armHW(0, 1, 1, 0, 1, 1, 0, shH, 2), nil, map[int]uint32{0: 0x00001234, 1: 0x02000102}, nil},
		{"LDRH immediate uses both offset nibbles", armHW(1, 1, 1, 0, 1, 1, 0, shH, 0x12), nil, map[int]uint32{0: 0x00007777}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := armCPSR(0x1F, 0)
			c := newARMTestCPU(initial)
			c.Registers.Common[0] = 0xDEADBEEF
			c.Registers.Common[1] = base
			for r, v := range tt.regs {
				c.Registers.Common[r] = v
			}

			for addr := uint32(0x020000E0); addr <= 0x02000120; addr += 4 {
				c.Bus.Write32(addr, 0xAABBCCDD)
			}
			c.Bus.Write32(0x02000100, 0xABCD1234)
			c.Bus.Write32(0x020000FC, 0x55667788)
			c.Bus.Write32(0x02000110, 0x77770000)

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.HalfWord(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			for addr, v := range tt.wantMem {
				armCheckMemory(t, tt.name, tt.opcode, c, addr, v)
			}
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, initial)
		})
	}
}

func TestBlock(t *testing.T) {
	const (
		rn   = uint32(10)
		base = uint32(0x02000100)
	)

	pattern := func(addr uint32) uint32 {
		return 0x55000000 | (addr & 0xFFFF)
	}

	tests := []struct {
		name     string
		opcode   uint32
		override map[uint32]uint32
		wantRegs map[int]uint32
		wantMem  map[uint32]uint32
	}{
		{
			"STMIA with write-back", armBlock(0, 1, 1, 0, rn, 0x0007), nil,
			map[int]uint32{10: 0x0200010C},
			map[uint32]uint32{0x02000100: 0xC0DE0000, 0x02000104: 0xC0DE0001, 0x02000108: 0xC0DE0002},
		},
		{
			"STMIB with write-back", armBlock(1, 1, 1, 0, rn, 0x0007), nil,
			map[int]uint32{10: 0x0200010C},
			map[uint32]uint32{0x02000104: 0xC0DE0000, 0x02000108: 0xC0DE0001, 0x0200010C: 0xC0DE0002},
		},
		{
			"STMDA with write-back", armBlock(0, 0, 1, 0, rn, 0x0007), nil,
			map[int]uint32{10: 0x020000F4},
			map[uint32]uint32{0x020000F8: 0xC0DE0000, 0x020000FC: 0xC0DE0001, 0x02000100: 0xC0DE0002},
		},
		{
			"STMDB with write-back", armBlock(1, 0, 1, 0, rn, 0x0007), nil,
			map[int]uint32{10: 0x020000F4},
			map[uint32]uint32{0x020000F4: 0xC0DE0000, 0x020000F8: 0xC0DE0001, 0x020000FC: 0xC0DE0002},
		},
		{
			"STMIA without write-back", armBlock(0, 1, 0, 0, rn, 0x0007), nil,
			nil,
			map[uint32]uint32{0x02000100: 0xC0DE0000, 0x02000104: 0xC0DE0001, 0x02000108: 0xC0DE0002},
		},
		{
			"STMIA stores high registers in order", armBlock(0, 1, 1, 0, rn, 0x0810), nil,
			map[int]uint32{10: 0x02000108},
			map[uint32]uint32{0x02000100: 0xC0DE0004, 0x02000104: 0xC0DE000B},
		},
		{
			"LDMIA with write-back", armBlock(0, 1, 1, 1, rn, 0x0007), nil,
			map[int]uint32{0: 0x55000100, 1: 0x55000104, 2: 0x55000108, 10: 0x0200010C},
			nil,
		},
		{
			"LDMIB with write-back", armBlock(1, 1, 1, 1, rn, 0x0007), nil,
			map[int]uint32{0: 0x55000104, 1: 0x55000108, 2: 0x5500010C, 10: 0x0200010C},
			nil,
		},
		{
			"LDMDA with write-back", armBlock(0, 0, 1, 1, rn, 0x0007), nil,
			map[int]uint32{0: 0x550000F8, 1: 0x550000FC, 2: 0x55000100, 10: 0x020000F4},
			nil,
		},
		{
			"LDMDB with write-back", armBlock(1, 0, 1, 1, rn, 0x0007), nil,
			map[int]uint32{0: 0x550000F4, 1: 0x550000F8, 2: 0x550000FC, 10: 0x020000F4},
			nil,
		},
		{
			"LDMIA without write-back", armBlock(0, 1, 0, 1, rn, 0x0007), nil,
			map[int]uint32{0: 0x55000100, 1: 0x55000104, 2: 0x55000108},
			nil,
		},
		{
			"LDMIA with Rn in list keeps the loaded value", armBlock(0, 1, 1, 1, rn, 0x0401), nil,
			map[int]uint32{0: 0x55000100, 10: 0x55000104},
			nil,
		},
		{
			"LDMIA loading PC branches", armBlock(0, 1, 0, 1, rn, 0x8000),
			map[uint32]uint32{0x02000100: 0x08000400},
			map[int]uint32{15: 0x08000400},
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := armCPSR(0x1F, 0)
			c := newARMTestCPU(initial)
			for i := 0; i < 15; i++ {
				c.Registers.Common[i] = 0xC0DE0000 + uint32(i)
			}
			c.Registers.Common[rn] = base

			memWant := map[uint32]uint32{}
			for addr := uint32(0x020000E0); addr <= 0x02000120; addr += 4 {
				c.Bus.Write32(addr, pattern(addr))
				memWant[addr] = pattern(addr)
			}
			for addr, v := range tt.override {
				c.Bus.Write32(addr, v)
				memWant[addr] = v
			}
			for addr, v := range tt.wantMem {
				memWant[addr] = v
			}

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.Block(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			for addr, v := range memWant {
				armCheckMemory(t, tt.name, tt.opcode, c, addr, v)
			}
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, initial)
		})
	}
}

func TestSingleDataSwap(t *testing.T) {
	tests := []struct {
		name     string
		opcode   uint32
		base     uint32
		wantRegs map[int]uint32
		wantMem  uint32
	}{
		{"SWP swaps a word", armSWP(0, 1, 0, 2), 0x02000100, map[int]uint32{0: 0x12345678}, 0xCAFEBABE},
		{"SWPB swaps one byte", armSWP(1, 1, 0, 2), 0x02000101, map[int]uint32{0: 0x00000056}, 0x1234BE78},
		{"SWP with Rd equal to Rm", armSWP(0, 1, 0, 0), 0x02000100, map[int]uint32{0: 0x12345678}, 0xDEADBEEF},
		{"SWP misaligned rotates the loaded word", armSWP(0, 1, 0, 2), 0x02000101, map[int]uint32{0: 0x78123456}, 0xCAFEBABE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := armCPSR(0x1F, 0)
			c := newARMTestCPU(initial)
			c.Registers.Common[0] = 0xDEADBEEF
			c.Registers.Common[1] = tt.base
			c.Registers.Common[2] = 0xCAFEBABE
			c.Bus.Write32(0x02000100, 0x12345678)

			want := c.Registers.Common
			for r, v := range tt.wantRegs {
				want[r] = v
			}

			c.SingleDataSwap(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			armCheckMemory(t, tt.name, tt.opcode, c, 0x02000100, tt.wantMem)
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, initial)
		})
	}
}

func TestDataProcessing(t *testing.T) {
	const r2 = uint32(2)

	tests := []struct {
		name    string
		opcode  uint32
		regs    map[int]uint32
		in      uint32
		wantRd  uint32
		noWrite bool
		out     uint32
	}{
		{"AND without S keeps flags", armDP(0, 0x0, 0, 1, 0, r2), map[int]uint32{1: 0xF0F0F0F0, 2: 0xFF00FF00}, armN | armZ | armC | armV, 0xF000F000, false, armN | armZ | armC | armV},
		{"ANDS sets Z and keeps C and V", armDP(0, 0x0, 1, 1, 0, r2), map[int]uint32{1: 0x0F, 2: 0xF0}, armC | armV, 0, false, armZ | armC | armV},
		{"EORS sets N", armDP(0, 0x1, 1, 1, 0, r2), map[int]uint32{1: 0xFF00FF00, 2: 0x0FF00FF0}, 0, 0xF0F0F0F0, false, armN},
		{"SUB", armDP(0, 0x2, 0, 1, 0, r2), map[int]uint32{1: 10, 2: 3}, 0, 7, false, 0},
		{"SUBS without borrow sets C", armDP(0, 0x2, 1, 1, 0, r2), map[int]uint32{1: 10, 2: 3}, 0, 7, false, armC},
		{"SUBS with borrow clears C", armDP(0, 0x2, 1, 1, 0, r2), map[int]uint32{1: 3, 2: 10}, armC, 0xFFFFFFF9, false, armN},
		{"SUBS signed overflow sets V", armDP(0, 0x2, 1, 1, 0, r2), map[int]uint32{1: 0x80000000, 2: 1}, 0, 0x7FFFFFFF, false, armC | armV},
		{"SUBS equal sets Z and C", armDP(0, 0x2, 1, 1, 0, r2), map[int]uint32{1: 5, 2: 5}, 0, 0, false, armZ | armC},
		{"RSBS", armDP(0, 0x3, 1, 1, 0, r2), map[int]uint32{1: 3, 2: 10}, 0, 7, false, armC},
		{"ADD", armDP(0, 0x4, 0, 1, 0, r2), map[int]uint32{1: 5, 2: 7}, 0, 12, false, 0},
		{"ADDS unsigned carry", armDP(0, 0x4, 1, 1, 0, r2), map[int]uint32{1: 0xFFFFFFFF, 2: 1}, 0, 0, false, armZ | armC},
		{"ADDS signed overflow", armDP(0, 0x4, 1, 1, 0, r2), map[int]uint32{1: 0x7FFFFFFF, 2: 1}, 0, 0x80000000, false, armN | armV},
		{"ADC adds carry in", armDP(0, 0x5, 0, 1, 0, r2), map[int]uint32{1: 5, 2: 7}, armC, 13, false, armC},
		{"ADC without carry in", armDP(0, 0x5, 0, 1, 0, r2), map[int]uint32{1: 5, 2: 7}, 0, 12, false, 0},
		{"ADCS carry produced by carry in", armDP(0, 0x5, 1, 1, 0, r2), map[int]uint32{1: 0xFFFFFFFF, 2: 0}, armC, 0, false, armZ | armC},
		{"SBC with carry set", armDP(0, 0x6, 0, 1, 0, r2), map[int]uint32{1: 10, 2: 3}, armC, 7, false, armC},
		{"SBC with carry clear subtracts one more", armDP(0, 0x6, 0, 1, 0, r2), map[int]uint32{1: 10, 2: 3}, 0, 6, false, 0},
		{"SBCS borrow from carry clear", armDP(0, 0x6, 1, 1, 0, r2), map[int]uint32{1: 3, 2: 3}, 0, 0xFFFFFFFF, false, armN},
		{"RSC with carry clear", armDP(0, 0x7, 0, 1, 0, r2), map[int]uint32{1: 3, 2: 10}, 0, 6, false, 0},
		{"TST sets Z and does not write Rd", armDP(0, 0x8, 1, 1, 0, r2), map[int]uint32{1: 0xF0, 2: 0x0F}, armN | armC, 0, true, armZ | armC},
		{"TST sets N", armDP(0, 0x8, 1, 1, 0, r2), map[int]uint32{1: 0x80000000, 2: 0xFFFFFFFF}, 0, 0, true, armN},
		{"TEQ uses XOR", armDP(0, 0x9, 1, 1, 0, r2), map[int]uint32{1: 0xFF, 2: 0xFF}, 0, 0, true, armZ},
		{"CMP equal", armDP(0, 0xA, 1, 1, 0, r2), map[int]uint32{1: 5, 2: 5}, 0, 0, true, armZ | armC},
		{"CMP less than", armDP(0, 0xA, 1, 1, 0, r2), map[int]uint32{1: 3, 2: 5}, armC, 0, true, armN},
		{"CMP signed overflow", armDP(0, 0xA, 1, 1, 0, r2), map[int]uint32{1: 0x80000000, 2: 1}, 0, 0, true, armC | armV},
		{"CMN carry and zero", armDP(0, 0xB, 1, 1, 0, r2), map[int]uint32{1: 0xFFFFFFFF, 2: 1}, 0, 0, true, armZ | armC},
		{"CMN signed overflow", armDP(0, 0xB, 1, 1, 0, r2), map[int]uint32{1: 0x7FFFFFFF, 2: 1}, 0, 0, true, armN | armV},
		{"ORR", armDP(0, 0xC, 0, 1, 0, r2), map[int]uint32{1: 0xF0, 2: 0x0F}, 0, 0xFF, false, 0},
		{"MOV keeps all 32 bits", armDP(0, 0xD, 0, 0, 0, r2), map[int]uint32{2: 0x12345678}, armN | armZ | armC | armV, 0x12345678, false, armN | armZ | armC | armV},
		{"MOVS zero sets Z", armDP(0, 0xD, 1, 0, 0, r2), map[int]uint32{2: 0}, armN, 0, false, armZ},
		{"BIC", armDP(0, 0xE, 0, 1, 0, r2), map[int]uint32{1: 0xFF, 2: 0x0F}, 0, 0xF0, false, 0},
		{"MVNS sets N", armDP(0, 0xF, 1, 0, 0, r2), map[int]uint32{2: 0}, 0, 0xFFFFFFFF, false, armN},

		{"MOVS immediate without rotate keeps C", armDP(1, 0xD, 1, 0, 0, armImm(0xFF, 0)), nil, armC, 0xFF, false, armC},
		{"MOVS rotated immediate sets C from bit 31", armDP(1, 0xD, 1, 0, 0, armImm(0xFF, 4)), nil, 0, 0xFF000000, false, armN | armC},
		{"MOV immediate rotate amount is doubled", armDP(1, 0xD, 0, 0, 0, armImm(0x03, 1)), nil, 0, 0xC0000000, false, 0},
		{"MOVS LSL #4", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armLSL, 4)), map[int]uint32{2: 0x10000001}, 0, 0x10, false, armC},
		{"MOVS LSL #0 keeps C", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armLSL, 0)), map[int]uint32{2: 5}, armC, 5, false, armC},
		{"MOVS LSR #32 (encoded #0)", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armLSR, 0)), map[int]uint32{2: 0x80000000}, 0, 0, false, armZ | armC},
		{"MOVS ASR #32 (encoded #0)", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armASR, 0)), map[int]uint32{2: 0x80000000}, 0, 0xFFFFFFFF, false, armN | armC},
		{"MOVS ASR #4", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armASR, 4)), map[int]uint32{2: 0x80000018}, 0, 0xF8000001, false, armN | armC},
		{"MOV ROR #8", armDP(0, 0xD, 0, 0, 0, armShiftImm(2, armROR, 8)), map[int]uint32{2: 0x12345678}, 0, 0x78123456, false, 0},
		{"MOVS RRX (encoded ROR #0)", armDP(0, 0xD, 1, 0, 0, armShiftImm(2, armROR, 0)), map[int]uint32{2: 0x00000002}, armC, 0x80000001, false, armN},
		{"MOVS LSL by register", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armLSL, 3)), map[int]uint32{2: 0x10000001, 3: 4}, 0, 0x10, false, armC},
		{"MOVS LSR by register 0 keeps value and C", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armLSR, 3)), map[int]uint32{2: 0x80000000, 3: 0}, armC, 0x80000000, false, armN | armC},
		{"MOVS LSR by register 32", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armLSR, 3)), map[int]uint32{2: 0x80000000, 3: 32}, 0, 0, false, armZ | armC},
		{"MOVS LSL by register 32", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armLSL, 3)), map[int]uint32{2: 1, 3: 32}, 0, 0, false, armZ | armC},
		{"MOVS LSL by register 33", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armLSL, 3)), map[int]uint32{2: 1, 3: 33}, armC, 0, false, armZ},
		{"MOVS ASR by register 40", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armASR, 3)), map[int]uint32{2: 0x80000000, 3: 40}, 0, 0xFFFFFFFF, false, armN | armC},
		{"MOVS ROR by register 32", armDP(0, 0xD, 1, 0, 0, armShiftReg(2, armROR, 3)), map[int]uint32{2: 0x80000001, 3: 32}, 0, 0x80000001, false, armN | armC},
		{"Register shift uses only the low byte of Rs", armDP(0, 0xD, 0, 0, 0, armShiftReg(2, armLSL, 3)), map[int]uint32{2: 1, 3: 0x104}, 0, 0x10, false, 0},

		{"ADD reads PC as $+8", armDP(1, 0x4, 0, 15, 0, armImm(0, 0)), nil, 0, armInstrAddr + 8, false, 0},
		{"Register-shifted operand reads PC as $+12", armDP(0, 0xD, 0, 0, 0, armShiftReg(15, armLSL, 3)), map[int]uint32{3: 0}, 0, armInstrAddr + 12, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newARMTestCPU(armCPSR(0x1F, tt.in))
			for r, v := range tt.regs {
				c.Registers.Common[r] = v
			}

			want := c.Registers.Common
			if !tt.noWrite {
				want[0] = tt.wantRd
			}

			c.DataProcessing(tt.opcode)

			armCheckRegisters(t, tt.name, tt.opcode, c.Registers.Common, want)
			armCheckCPSR(t, tt.name, tt.opcode, c.Registers.CPSR, armCPSR(0x1F, tt.out))
		})
	}
}
