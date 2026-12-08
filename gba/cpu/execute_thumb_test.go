package cpu

import (
	"fmt"
	"testing"
)

func TestMoveShiftedRegister(t *testing.T) {
	tests := []struct {
		name      string
		operation uint16 // 0 = LSL, 1 = LSR, 2 = ASR
		amount    uint16 // Encoded 5-bit immediate
		input     uint32
		initialC  uint32
		want      uint32
		wantN     uint32
		wantZ     uint32
		wantC     uint32
	}{
		{
			name:      "LSL zero preserves set carry",
			operation: 0,
			amount:    0,
			input:     0x12345678,
			initialC:  1,
			want:      0x12345678,
			wantC:     1,
		},
		{
			name:      "LSL zero preserves clear carry",
			operation: 0,
			amount:    0,
			input:     0x80000000,
			want:      0x80000000,
			wantN:     1,
		},
		{
			name:      "LSL zero input sets Z",
			operation: 0,
			amount:    0,
			input:     0,
			want:      0,
			wantZ:     1,
		},
		{
			name:      "LSL one sets carry from bit 31",
			operation: 0,
			amount:    1,
			input:     0x80000001,
			want:      0x00000002,
			wantC:     1,
		},
		{
			name:      "LSL one sets N and clears carry",
			operation: 0,
			amount:    1,
			input:     0x40000000,
			initialC:  1,
			want:      0x80000000,
			wantN:     1,
		},
		{
			name:      "LSL shifts all set bits out",
			operation: 0,
			amount:    1,
			input:     0x80000000,
			want:      0,
			wantZ:     1,
			wantC:     1,
		},
		{
			name:      "LSL 31 sets carry from original bit 1",
			operation: 0,
			amount:    31,
			input:     0x00000003,
			want:      0x80000000,
			wantN:     1,
			wantC:     1,
		},
		{
			name:      "LSR one sets carry from bit 0",
			operation: 1,
			amount:    1,
			input:     0x80000001,
			want:      0x40000000,
			wantC:     1,
		},
		{
			name:      "LSR one clears carry",
			operation: 1,
			amount:    1,
			input:     0x80000002,
			initialC:  1,
			want:      0x40000001,
		},
		{
			name:      "LSR 31 sets carry from original bit 30",
			operation: 1,
			amount:    31,
			input:     0xC0000000,
			want:      1,
			wantC:     1,
		},
		{
			name:      "LSR encoded zero means 32 with carry set",
			operation: 1,
			amount:    0,
			input:     0x80000000,
			want:      0,
			wantZ:     1,
			wantC:     1,
		},
		{
			name:      "LSR encoded zero means 32 with carry clear",
			operation: 1,
			amount:    0,
			input:     0x7FFFFFFF,
			initialC:  1,
			want:      0,
			wantZ:     1,
		},
		{
			name:      "ASR one preserves negative sign",
			operation: 2,
			amount:    1,
			input:     0x80000001,
			want:      0xC0000000,
			wantN:     1,
			wantC:     1,
		},
		{
			name:      "ASR one clears carry",
			operation: 2,
			amount:    1,
			input:     0x80000002,
			initialC:  1,
			want:      0xC0000001,
			wantN:     1,
		},
		{
			name:      "ASR positive one becomes zero",
			operation: 2,
			amount:    1,
			input:     1,
			want:      0,
			wantZ:     1,
			wantC:     1,
		},
		{
			name:      "ASR 31 uses original bit 30 for carry",
			operation: 2,
			amount:    31,
			input:     0x80000000,
			initialC:  1,
			want:      0xFFFFFFFF,
			wantN:     1,
		},
		{
			name:      "ASR encoded zero means 32 for negative input",
			operation: 2,
			amount:    0,
			input:     0x80000000,
			want:      0xFFFFFFFF,
			wantN:     1,
			wantC:     1,
		},
		{
			name:      "ASR encoded zero means 32 for positive input",
			operation: 2,
			amount:    0,
			input:     0x7FFFFFFF,
			initialC:  1,
			want:      0,
			wantZ:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operationName := []string{"LSL", "LSR", "ASR"}[tt.operation]
			effectiveAmount := tt.amount

			if tt.operation != 0 && effectiveAmount == 0 {
				effectiveAmount = 32
			}

			resultReason := fmt.Sprintf(
				"%s shifts %#08x by %d bits",
				operationName, tt.input, effectiveAmount,
			)

			switch tt.operation {
			case 0:
				resultReason += ", filling with zeros and discarding bits beyond bit 31"
			case 1:
				resultReason += ", filling the upper bits with zeros"
			case 2:
				resultReason += ", filling the upper bits with the original sign bit"
			}

			carryReason := ""
			if tt.operation == 0 {
				if tt.amount == 0 {
					carryReason = "LSL #0 preserves the original carry flag"
				} else {
					carryReason = fmt.Sprintf(
						"LSL #%d copies original bit %d into C",
						tt.amount, 32-tt.amount,
					)
				}
			} else {
				carryReason = fmt.Sprintf(
					"%s by %d copies original bit %d into C",
					operationName, effectiveAmount, effectiveAmount-1,
				)
			}

			for _, initialV := range []uint32{0, 1} {
				for _, rd := range []uint16{2, 1} {
					name := fmt.Sprintf("V=%d/Rd=%d", initialV, rd)

					t.Run(name, func(t *testing.T) {
						c := CPU{
							Registers: &Registers{},
						}

						const rs uint16 = 1
						const flagMask CPSR = 0xF0000000
						const otherBits CPSR = 0x0000003F

						c.Registers.Common[rs] = tt.input
						c.Registers.CPSR = otherBits

						// Start N and Z opposite to their expected values.
						c.Registers.SetCPSRBit(N, 1-tt.wantN)
						c.Registers.SetCPSRBit(Z, 1-tt.wantZ)
						c.Registers.SetCPSRBit(C, tt.initialC)
						c.Registers.SetCPSRBit(V, initialV)

						// Bits 15–13 = 000
						// Bits 12–11 = operation
						// Bits 10–6  = encoded shift amount
						// Bits 5–3   = Rs
						// Bits 2–0   = Rd
						opcode := tt.operation<<11 |
							tt.amount<<6 |
							rs<<3 |
							rd

						c.MoveShiftedRegister(opcode)

						if got := c.Registers.Common[rd]; got != tt.want {
							t.Errorf(
								"Result mismatch\nReason: %s\nExpected: %#08x\nGot:      %#08x",
								resultReason, tt.want, got,
							)
						}

						if rd != rs {
							if got := c.Registers.Common[rs]; got != tt.input {
								t.Errorf(
									"Source register changed\nReason: Rs must retain its original value when Rd differs from Rs\nExpected: %#08x\nGot:      %#08x",
									tt.input, got,
								)
							}
						}

						flagChecks := []struct {
							name   string
							index  CPSRIndex
							want   uint32
							reason string
						}{
							{
								name:  "N",
								index: N,
								want:  tt.wantN,
								reason: fmt.Sprintf(
									"N must equal bit 31 of the expected result %#08x",
									tt.want,
								),
							},
							{
								name:   "Z",
								index:  Z,
								want:   tt.wantZ,
								reason: "Z must be 1 when the 32-bit result is zero, otherwise 0",
							},
							{
								name:   "C",
								index:  C,
								want:   tt.wantC,
								reason: carryReason,
							},
							{
								name:   "V",
								index:  V,
								want:   initialV,
								reason: "MoveShiftedRegister must preserve the original V flag",
							},
						}

						for _, flag := range flagChecks {
							if got := c.Registers.GetCPSRBit(flag.index); got != flag.want {
								t.Errorf(
									"%s flag mismatch\nReason: %s\nExpected: %d\nGot:      %d",
									flag.name, flag.reason, flag.want, got,
								)
							}
						}

						if got := c.Registers.CPSR &^ flagMask; got != otherBits {
							t.Errorf(
								"CPSR mismatch\nReason: All CPSR bits outside NZCV must be preserved\nExpected: %#08x\nGot:      %#08x",
								otherBits, got,
							)
						}
					})
				}
			}
		})
	}
}

const (
	thumbTestN uint32 = 8
	thumbTestZ uint32 = 4
	thumbTestC uint32 = 2
	thumbTestV uint32 = 1

	thumbTestNZCV = thumbTestN | thumbTestZ | thumbTestC | thumbTestV
)

// checkThumbFlags checks selected flags and preservation of other CPSR bits.
func checkThumbFlags(
	t *testing.T,
	registers *Registers,
	want uint32,
	checkMask uint32,
	original CPSR,
	reason string,
) {
	t.Helper()

	flags := []struct {
		name  string
		index CPSRIndex
		mask  uint32
	}{
		{"N", N, thumbTestN},
		{"Z", Z, thumbTestZ},
		{"C", C, thumbTestC},
		{"V", V, thumbTestV},
	}

	for _, flag := range flags {
		if checkMask&flag.mask == 0 {
			continue
		}

		expected := uint32(0)
		if want&flag.mask != 0 {
			expected = 1
		}

		got := registers.GetCPSRBit(flag.index)
		if got != expected {
			t.Errorf(
				"%s flag mismatch\nReason: %s\nExpected: %d\nGot:      %d",
				flag.name, reason, expected, got,
			)
		}
	}

	const flagMask CPSR = 0xF0000000
	wantOther := original &^ flagMask
	gotOther := registers.CPSR &^ flagMask

	if gotOther != wantOther {
		t.Errorf(
			"CPSR mismatch\nReason: Bits outside NZCV must be preserved\nExpected: %#08x\nGot:      %#08x",
			wantOther, gotOther,
		)
	}
}

func setThumbTestFlags(registers *Registers, flags uint32) {
	// System mode with the Thumb bit set.
	registers.CPSR = CPSR(0x3F) | CPSR(flags)<<28
}

func checkThumbRegisters(
	t *testing.T,
	got CommonRegisters,
	want CommonRegisters,
	reason string,
) {
	t.Helper()

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(
				"R%d mismatch\nReason: %s; only the destination may change when the instruction writes a result\nExpected: %#08x\nGot:      %#08x",
				index, reason, want[index], got[index],
			)
		}
	}
}

func TestAddSub(t *testing.T) {
	tests := []struct {
		name   string
		op     uint16
		a      uint32
		b      uint32 // Register value or 3-bit immediate
		want   uint32
		flags  uint32
		reason string
	}{
		{
			name:   "ADD register ordinary",
			op:     0,
			a:      5,
			b:      3,
			want:   8,
			reason: "5 + 3 = 8, with no carry or signed overflow",
		},
		{
			name:   "ADD register wraps to zero",
			op:     0,
			a:      0xFFFFFFFF,
			b:      1,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Unsigned addition carries out; signed -1 + 1 fits",
		},
		{
			name:   "ADD register positive signed overflow",
			op:     0,
			a:      0x7FFFFFFF,
			b:      1,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestV,
			reason: "Two nonnegative operands produce a negative signed result",
		},
		{
			name:   "ADD register negative signed overflow",
			op:     0,
			a:      0x80000000,
			b:      0x80000000,
			want:   0,
			flags:  thumbTestZ | thumbTestC | thumbTestV,
			reason: "Two negative operands overflow to zero and produce unsigned carry",
		},
		{
			name:   "ADD register negative result without overflow",
			op:     0,
			a:      0xFFFFFFFF,
			b:      0xFFFFFFFF,
			want:   0xFFFFFFFE,
			flags:  thumbTestN | thumbTestC,
			reason: "Signed -1 + -1 = -2 fits; unsigned addition carries out",
		},
		{
			name:   "SUB register ordinary",
			op:     1,
			a:      5,
			b:      3,
			want:   2,
			flags:  thumbTestC,
			reason: "5 - 3 = 2 with no unsigned borrow",
		},
		{
			name:   "SUB register equal operands",
			op:     1,
			a:      5,
			b:      5,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Equal operands produce zero with no borrow",
		},
		{
			name:   "SUB register borrow",
			op:     1,
			a:      3,
			b:      5,
			want:   0xFFFFFFFE,
			flags:  thumbTestN,
			reason: "3 - 5 wraps to -2 and requires an unsigned borrow",
		},
		{
			name:   "SUB register negative minus positive overflow",
			op:     1,
			a:      0x80000000,
			b:      1,
			want:   0x7FFFFFFF,
			flags:  thumbTestC | thumbTestV,
			reason: "Signed minimum minus 1 overflows; unsigned operands need no borrow",
		},
		{
			name:   "SUB register positive minus negative overflow",
			op:     1,
			a:      0x7FFFFFFF,
			b:      0xFFFFFFFF,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestV,
			reason: "Signed maximum minus -1 overflows; unsigned subtraction borrows",
		},
		{
			name:   "ADD immediate maximum immediate",
			op:     2,
			a:      5,
			b:      7,
			want:   12,
			reason: "The 3-bit immediate 7 is added directly",
		},
		{
			name:   "ADD immediate zero updates flags",
			op:     2,
			a:      0x80000000,
			b:      0,
			want:   0x80000000,
			flags:  thumbTestN,
			reason: "Adding zero preserves the value and clears C and V",
		},
		{
			name:   "ADD immediate carry",
			op:     2,
			a:      0xFFFFFFFF,
			b:      1,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Adding 1 wraps to zero with unsigned carry",
		},
		{
			name:   "ADD immediate signed overflow",
			op:     2,
			a:      0x7FFFFFFF,
			b:      1,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestV,
			reason: "Signed maximum plus 1 overflows",
		},
		{
			name:   "SUB immediate ordinary",
			op:     3,
			a:      10,
			b:      7,
			want:   3,
			flags:  thumbTestC,
			reason: "10 - 7 = 3 with no borrow",
		},
		{
			name:   "SUB immediate borrow",
			op:     3,
			a:      0,
			b:      1,
			want:   0xFFFFFFFF,
			flags:  thumbTestN,
			reason: "0 - 1 requires a borrow and produces signed -1",
		},
		{
			name:   "SUB immediate signed overflow",
			op:     3,
			a:      0x80000000,
			b:      1,
			want:   0x7FFFFFFF,
			flags:  thumbTestC | thumbTestV,
			reason: "Signed minimum minus 1 overflows",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// R0 is separate, R1 aliases the first operand,
			// and R2 aliases the second register operand.
			for _, rd := range []uint16{0, 1, 2} {
				for _, initialFlags := range []uint32{0, thumbTestNZCV} {
					c := CPU{Registers: &Registers{}}
					c.Registers.Common[0] = 0xDEADBEEF
					c.Registers.Common[1] = tt.a
					c.Registers.Common[2] = tt.b
					setThumbTestFlags(c.Registers, initialFlags)

					originalCPSR := c.Registers.CPSR
					wantRegisters := c.Registers.Common
					wantRegisters[rd] = tt.want

					const rs uint16 = 1
					operandField := uint16(2)
					if tt.op >= 2 {
						operandField = uint16(tt.b)
					}

					opcode := uint16(0x1800) |
						tt.op<<9 |
						operandField<<6 |
						rs<<3 |
						rd

					c.AddSub(opcode)

					t.Logf("Rd=%d, initial NZCV=%04b", rd, initialFlags)
					checkThumbRegisters(
						t, c.Registers.Common, wantRegisters, tt.reason,
					)
					checkThumbFlags(
						t, c.Registers, tt.flags, thumbTestNZCV,
						originalCPSR, tt.reason,
					)
				}
			}
		})
	}
}

func TestMovCmpAddSubImm(t *testing.T) {
	tests := []struct {
		name   string
		op     uint16
		a      uint32
		nn     uint16
		want   uint32
		flags  uint32
		reason string
	}{
		{
			name:   "MOV zero",
			op:     0,
			a:      0xFFFFFFFF,
			nn:     0,
			want:   0,
			flags:  thumbTestZ,
			reason: "MOV zero sets Z and clears N while preserving C and V",
		},
		{
			name:   "MOV full 8-bit immediate",
			op:     0,
			a:      0,
			nn:     255,
			want:   255,
			reason: "MOV uses all 8 immediate bits and preserves C and V",
		},
		{
			name:   "CMP equal",
			op:     1,
			a:      200,
			nn:     200,
			want:   200,
			flags:  thumbTestZ | thumbTestC,
			reason: "Equal values set Z and C; CMP preserves Rd",
		},
		{
			name:   "CMP greater",
			op:     1,
			a:      10,
			nn:     3,
			want:   10,
			flags:  thumbTestC,
			reason: "10 - 3 needs no borrow; CMP preserves Rd",
		},
		{
			name:   "CMP less",
			op:     1,
			a:      3,
			nn:     5,
			want:   3,
			flags:  thumbTestN,
			reason: "3 - 5 produces a negative temporary result and borrows",
		},
		{
			name:   "CMP signed overflow",
			op:     1,
			a:      0x80000000,
			nn:     1,
			want:   0x80000000,
			flags:  thumbTestC | thumbTestV,
			reason: "The temporary signed subtraction overflows; Rd is preserved",
		},
		{
			name:   "ADD full 8-bit immediate",
			op:     2,
			a:      1,
			nn:     255,
			want:   256,
			reason: "1 + 255 = 256 with no carry or overflow",
		},
		{
			name:   "ADD carry",
			op:     2,
			a:      0xFFFFFFFF,
			nn:     1,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Unsigned addition wraps to zero; signed -1 + 1 fits",
		},
		{
			name:   "ADD signed overflow",
			op:     2,
			a:      0x7FFFFFFF,
			nn:     1,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestV,
			reason: "Signed maximum plus 1 overflows",
		},
		{
			name:   "ADD negative becomes zero without signed overflow",
			op:     2,
			a:      0xFFFFFFFF,
			nn:     1,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Different-sign addition cannot produce signed overflow",
		},
		{
			name:   "SUB full 8-bit immediate",
			op:     3,
			a:      256,
			nn:     255,
			want:   1,
			flags:  thumbTestC,
			reason: "256 - 255 = 1 with no borrow",
		},
		{
			name:   "SUB equal",
			op:     3,
			a:      255,
			nn:     255,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "Equal operands produce zero with no borrow",
		},
		{
			name:   "SUB borrow without signed overflow",
			op:     3,
			a:      0,
			nn:     1,
			want:   0xFFFFFFFF,
			flags:  thumbTestN,
			reason: "0 - 1 = -1 fits as signed but needs an unsigned borrow",
		},
		{
			name:   "SUB signed overflow",
			op:     3,
			a:      0x80000000,
			nn:     1,
			want:   0x7FFFFFFF,
			flags:  thumbTestC | thumbTestV,
			reason: "Signed minimum minus 1 overflows",
		},
		{
			name:   "SUB negative without overflow",
			op:     3,
			a:      0xFFFFFFFF,
			nn:     1,
			want:   0xFFFFFFFE,
			flags:  thumbTestN | thumbTestC,
			reason: "Signed -1 - 1 = -2 fits, and unsigned subtraction needs no borrow",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rd := range []uint16{0, 3, 7} {
				for _, initialFlags := range []uint32{0, thumbTestNZCV} {
					c := CPU{Registers: &Registers{}}
					c.Registers.Common[rd] = tt.a
					setThumbTestFlags(c.Registers, initialFlags)

					originalCPSR := c.Registers.CPSR
					wantRegisters := c.Registers.Common
					wantRegisters[rd] = tt.want

					wantFlags := tt.flags
					if tt.op == 0 {
						wantFlags |= initialFlags & (thumbTestC | thumbTestV)
					}

					opcode := uint16(0x2000) |
						tt.op<<11 |
						rd<<8 |
						tt.nn

					c.MovCmpAddSubImm(opcode)

					t.Logf("Rd=%d, initial NZCV=%04b", rd, initialFlags)
					checkThumbRegisters(
						t, c.Registers.Common, wantRegisters, tt.reason,
					)
					checkThumbFlags(
						t, c.Registers, wantFlags, thumbTestNZCV,
						originalCPSR, tt.reason,
					)
				}
			}
		})
	}
}

func TestALUOperations(t *testing.T) {
	tests := []struct {
		name    string
		op      uint16
		a       uint32
		b       uint32
		initial uint32
		want    uint32
		flags   uint32
		reason  string
	}{
		{
			name:    "AND bitwise result",
			op:      0x0,
			a:       0xF0,
			b:       0x3C,
			initial: thumbTestNZCV,
			want:    0x30,
			flags:   thumbTestC | thumbTestV,
			reason:  "Opcode 0 is AND; 0xF0 AND 0x3C = 0x30; C and V are preserved",
		},
		{
			name:    "AND zero",
			op:      0x0,
			a:       0xF0,
			b:       0x0F,
			initial: thumbTestNZCV,
			want:    0,
			flags:   thumbTestZ | thumbTestC | thumbTestV,
			reason:  "Disjoint bit patterns produce zero",
		},
		{
			name:    "EOR identical operands",
			op:      0x1,
			a:       0xAAAAAAAA,
			b:       0xAAAAAAAA,
			initial: thumbTestNZCV,
			want:    0,
			flags:   thumbTestZ | thumbTestC | thumbTestV,
			reason:  "A value XOR itself is zero; C and V are preserved",
		},
		{
			name:   "EOR negative result",
			op:     0x1,
			a:      0x80000000,
			b:      1,
			want:   0x80000001,
			flags:  thumbTestN,
			reason: "XOR sets the differing bits and the result has bit 31 set",
		},
		{
			name:    "LSL zero preserves carry",
			op:      0x2,
			a:       0x80000001,
			b:       0,
			initial: thumbTestC | thumbTestV,
			want:    0x80000001,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "A register shift count of zero preserves the value and C",
		},
		{
			name:    "LSL one",
			op:      0x2,
			a:       0x80000001,
			b:       1,
			initial: thumbTestV,
			want:    2,
			flags:   thumbTestC | thumbTestV,
			reason:  "LSL 1 shifts original bit 31 into C and preserves V",
		},
		{
			name:    "LSL 32",
			op:      0x2,
			a:       1,
			b:       32,
			initial: thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestC | thumbTestV,
			reason:  "LSL 32 produces zero and copies original bit 0 into C",
		},
		{
			name:    "LSL 33",
			op:      0x2,
			a:       0xFFFFFFFF,
			b:       33,
			initial: thumbTestC | thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestV,
			reason:  "LSL greater than 32 produces zero and clears C",
		},
		{
			name:   "LSL uses low eight count bits",
			op:     0x2,
			a:      1,
			b:      0x101,
			want:   2,
			reason: "0x101 AND 0xFF gives a shift count of 1",
		},
		{
			name:    "LSR zero preserves carry",
			op:      0x3,
			a:       0x80000000,
			b:       0,
			initial: thumbTestC | thumbTestV,
			want:    0x80000000,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "Register LSR count zero preserves the value and C",
		},
		{
			name:    "LSR one",
			op:      0x3,
			a:       0x80000001,
			b:       1,
			initial: thumbTestV,
			want:    0x40000000,
			flags:   thumbTestC | thumbTestV,
			reason:  "LSR fills with zero and copies original bit 0 into C",
		},
		{
			name:   "LSR 32",
			op:     0x3,
			a:      0x80000000,
			b:      32,
			want:   0,
			flags:  thumbTestZ | thumbTestC,
			reason: "LSR 32 produces zero and copies original bit 31 into C",
		},
		{
			name:    "LSR 33",
			op:      0x3,
			a:       0xFFFFFFFF,
			b:       33,
			initial: thumbTestC | thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestV,
			reason:  "LSR greater than 32 produces zero and clears C",
		},
		{
			name:    "ASR zero preserves carry",
			op:      0x4,
			a:       0x80000000,
			b:       0,
			initial: thumbTestC | thumbTestV,
			want:    0x80000000,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "Register ASR count zero preserves the value and C",
		},
		{
			name:    "ASR negative by one",
			op:      0x4,
			a:       0x80000001,
			b:       1,
			initial: thumbTestV,
			want:    0xC0000000,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "ASR replicates the original sign bit and shifts bit 0 into C",
		},
		{
			name:   "ASR negative by 32",
			op:     0x4,
			a:      0x80000000,
			b:      32,
			want:   0xFFFFFFFF,
			flags:  thumbTestN | thumbTestC,
			reason: "ASR 32 fills the result and C with the original sign bit",
		},
		{
			name:    "ASR negative by 255",
			op:      0x4,
			a:       0x80000000,
			b:       255,
			initial: thumbTestV,
			want:    0xFFFFFFFF,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "ASR counts above 32 retain sign-filled result and sign-bit carry",
		},
		{
			name:    "ASR positive by 33",
			op:      0x4,
			a:       0x7FFFFFFF,
			b:       33,
			initial: thumbTestC | thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestV,
			reason:  "Positive ASR by at least 32 produces zero and clears C",
		},
		{
			name:    "ADC includes set carry",
			op:      0x5,
			a:       5,
			b:       3,
			initial: thumbTestC | thumbTestV,
			want:    9,
			reason:  "ADC computes 5 + 3 + old C = 9 and recalculates C and V",
		},
		{
			name:    "ADC carry out",
			op:      0x5,
			a:       0xFFFFFFFF,
			b:       0,
			initial: thumbTestC,
			want:    0,
			flags:   thumbTestZ | thumbTestC,
			reason:  "0xFFFFFFFF + 0 + 1 wraps to zero with carry",
		},
		{
			name:    "ADC signed overflow from carry input",
			op:      0x5,
			a:       0x7FFFFFFF,
			b:       0,
			initial: thumbTestC,
			want:    0x80000000,
			flags:   thumbTestN | thumbTestV,
			reason:  "The incoming carry pushes signed maximum beyond its limit",
		},
		{
			name:   "ADC clear carry",
			op:     0x5,
			a:      5,
			b:      3,
			want:   8,
			reason: "ADC with old C clear computes 5 + 3",
		},
		{
			name:    "SBC set carry subtracts no extra borrow",
			op:      0x6,
			a:       5,
			b:       3,
			initial: thumbTestC,
			want:    2,
			flags:   thumbTestC,
			reason:  "SBC computes a - b - (1 - old C)",
		},
		{
			name:   "SBC clear carry subtracts extra one",
			op:     0x6,
			a:      5,
			b:      3,
			want:   1,
			flags:  thumbTestC,
			reason: "With old C clear, SBC computes 5 - 3 - 1",
		},
		{
			name:   "SBC equal operands with incoming borrow",
			op:     0x6,
			a:      5,
			b:      5,
			want:   0xFFFFFFFF,
			flags:  thumbTestN,
			reason: "5 - 5 - 1 requires an unsigned borrow",
		},
		{
			name:   "SBC operand plus borrow exceeds uint32",
			op:     0x6,
			a:      0xFFFFFFFF,
			b:      0xFFFFFFFF,
			want:   0xFFFFFFFF,
			flags:  thumbTestN,
			reason: "The full subtrahend is 0x100000000, so C must clear",
		},
		{
			name:   "SBC signed overflow",
			op:     0x6,
			a:      0x80000000,
			b:      0,
			want:   0x7FFFFFFF,
			flags:  thumbTestC | thumbTestV,
			reason: "Signed minimum minus the incoming borrow overflows",
		},
		{
			name:    "ROR zero preserves carry",
			op:      0x7,
			a:       1,
			b:       0,
			initial: thumbTestC | thumbTestV,
			want:    1,
			flags:   thumbTestC | thumbTestV,
			reason:  "ROR count zero preserves the value, C, and V",
		},
		{
			name:    "ROR one wraps bit zero",
			op:      0x7,
			a:       1,
			b:       1,
			initial: thumbTestV,
			want:    0x80000000,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "Bit 0 rotates into bit 31 and C",
		},
		{
			name:   "ROR 32 updates carry",
			op:     0x7,
			a:      0x80000001,
			b:      32,
			want:   0x80000001,
			flags:  thumbTestN | thumbTestC,
			reason: "A nonzero full rotation copies result bit 31 into C",
		},
		{
			name:   "ROR 33",
			op:     0x7,
			a:      1,
			b:      33,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestC,
			reason: "Rotating by 33 has the same result as rotating by 1",
		},
		{
			name:    "ROR count low byte zero",
			op:      0x7,
			a:       1,
			b:       0x100,
			initial: thumbTestC,
			want:    1,
			flags:   thumbTestC,
			reason:  "Only the low 8 count bits are used, making this a zero rotation",
		},
		{
			name:    "TST zero preserves destination",
			op:      0x8,
			a:       0xF0,
			b:       0x0F,
			initial: thumbTestC | thumbTestV,
			want:    0xF0,
			flags:   thumbTestZ | thumbTestC | thumbTestV,
			reason:  "Temporary AND is zero; Rd, C, and V are preserved",
		},
		{
			name:   "TST negative temporary result",
			op:     0x8,
			a:      0x80000001,
			b:      0x80000000,
			want:   0x80000001,
			flags:  thumbTestN,
			reason: "Temporary AND has bit 31 set; Rd is preserved",
		},
		{
			name:    "NEG zero",
			op:      0x9,
			a:       123,
			b:       0,
			initial: thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestC,
			reason:  "0 - 0 is zero with no borrow or signed overflow",
		},
		{
			name:   "NEG positive",
			op:     0x9,
			a:      123,
			b:      1,
			want:   0xFFFFFFFF,
			flags:  thumbTestN,
			reason: "0 - 1 produces -1 and requires a borrow",
		},
		{
			name:   "NEG signed minimum",
			op:     0x9,
			a:      0x80000000,
			b:      0x80000000,
			want:   0x80000000,
			flags:  thumbTestN | thumbTestV,
			reason: "Negating signed minimum overflows; the first operand is zero",
		},
		{
			name:   "CMP equal",
			op:     0xA,
			a:      5,
			b:      5,
			want:   5,
			flags:  thumbTestZ | thumbTestC,
			reason: "Temporary subtraction is zero with no borrow; Rd is preserved",
		},
		{
			name:   "CMP borrow",
			op:     0xA,
			a:      3,
			b:      5,
			want:   3,
			flags:  thumbTestN,
			reason: "Temporary 3 - 5 is negative and borrows",
		},
		{
			name:   "CMP signed overflow",
			op:     0xA,
			a:      0x80000000,
			b:      1,
			want:   0x80000000,
			flags:  thumbTestC | thumbTestV,
			reason: "Signed minimum minus 1 overflows; Rd is preserved",
		},
		{
			name:   "CMN carry",
			op:     0xB,
			a:      0xFFFFFFFF,
			b:      1,
			want:   0xFFFFFFFF,
			flags:  thumbTestZ | thumbTestC,
			reason: "Temporary addition wraps to zero with carry; Rd is preserved",
		},
		{
			name:   "CMN signed overflow",
			op:     0xB,
			a:      0x7FFFFFFF,
			b:      1,
			want:   0x7FFFFFFF,
			flags:  thumbTestN | thumbTestV,
			reason: "Temporary addition overflows signed range; Rd is preserved",
		},
		{
			name:    "ORR",
			op:      0xC,
			a:       0x80000000,
			b:       1,
			initial: thumbTestC | thumbTestV,
			want:    0x80000001,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "OR combines set bits and preserves C and V",
		},
		{
			name:    "MUL ordinary",
			op:      0xD,
			a:       3,
			b:       7,
			initial: thumbTestV,
			want:    21,
			flags:   thumbTestV,
			reason:  "3 * 7 = 21; MUL updates N and Z and preserves V",
		},
		{
			name:    "MUL wraps to zero",
			op:      0xD,
			a:       0x80000000,
			b:       2,
			initial: thumbTestV,
			want:    0,
			flags:   thumbTestZ | thumbTestV,
			reason:  "The low 32 product bits are zero; V is preserved",
		},
		{
			name:   "MUL negative result",
			op:     0xD,
			a:      0xFFFFFFFF,
			b:      2,
			want:   0xFFFFFFFE,
			flags:  thumbTestN,
			reason: "The low 32 product bits have bit 31 set",
		},
		{
			name:    "BIC",
			op:      0xE,
			a:       0xFF,
			b:       0x0F,
			initial: thumbTestC | thumbTestV,
			want:    0xF0,
			flags:   thumbTestC | thumbTestV,
			reason:  "BIC clears bits selected by Rs and preserves C and V",
		},
		{
			name:    "MVN zero input",
			op:      0xF,
			a:       123,
			b:       0,
			initial: thumbTestC | thumbTestV,
			want:    0xFFFFFFFF,
			flags:   thumbTestN | thumbTestC | thumbTestV,
			reason:  "Inverting zero sets every bit; C and V are preserved",
		},
		{
			name:   "MVN all bits set",
			op:     0xF,
			a:      123,
			b:      0xFFFFFFFF,
			want:   0,
			flags:  thumbTestZ,
			reason: "Inverting all set bits produces zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := CPU{Registers: &Registers{}}

			const rd uint16 = 3
			const rs uint16 = 6

			c.Registers.Common[rd] = tt.a
			c.Registers.Common[rs] = tt.b
			setThumbTestFlags(c.Registers, tt.initial)

			originalCPSR := c.Registers.CPSR
			wantRegisters := c.Registers.Common
			wantRegisters[rd] = tt.want

			opcode := uint16(0x4000) | tt.op<<6 | rs<<3 | rd

			// Recover within each subtest so a bad shift count
			// does not prevent the remaining cases from running.
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf(
						"Instruction panicked\nReason: %s\nExpected: Successful execution\nGot:      %v",
						tt.reason, recovered,
					)
				}
			}()

			c.ALUOperations(opcode)

			checkMask := uint32(thumbTestNZCV)
			if tt.op == 0xD {
				// ARM7TDMI MUL carry is unspecified.
				checkMask &^= thumbTestC
			}

			checkThumbRegisters(
				t, c.Registers.Common, wantRegisters, tt.reason,
			)
			checkThumbFlags(
				t, c.Registers, tt.flags, checkMask,
				originalCPSR, tt.reason,
			)
		})
	}
}

func TestHiRegisterOperations(t *testing.T) {
	const (
		baseCPSR CPSR = 0x0000003F // System mode, Thumb state
		flagMask CPSR = 0xF0000000
		allFlags CPSR = flagMask
	)

	tests := []struct {
		name        string
		op          uint16
		rd          uint16
		rs          uint16
		destination uint32
		source      uint32
		pc          uint32
		initial     CPSR
		wantValue   uint32
		wantPC      uint32
		wantCPSR    CPSR
		reason      string
	}{
		{
			name:        "ADD low source to high destination",
			op:          0,
			rd:          8,
			rs:          1,
			destination: 5,
			source:      3,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   8,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "R8 receives 5 + 3; high-register ADD preserves NZCV",
		},
		{
			name:        "ADD high source to low destination",
			op:          0,
			rd:          2,
			rs:          9,
			destination: 10,
			source:      20,
			pc:          0x1004,
			wantValue:   30,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR,
			reason:      "The source extension bit selects R9",
		},
		{
			name:        "ADD wraps without changing flags",
			op:          0,
			rd:          10,
			rs:          11,
			destination: 0xFFFFFFFF,
			source:      1,
			pc:          0x1004,
			initial:     CPSR(1) << V,
			wantValue:   0,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<V,
			reason:      "The result wraps to zero, but high-register ADD preserves NZCV",
		},
		{
			name:        "ADD same register",
			op:          0,
			rd:          8,
			rs:          8,
			destination: 7,
			source:      7,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   14,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "Both operands read the original R8 value",
		},
		{
			name:        "ADD reads PC operand",
			op:          0,
			rd:          8,
			rs:          15,
			destination: 2,
			source:      0x1006,
			pc:          0x1006,
			wantValue:   0x1008,
			wantPC:      0x1006,
			wantCPSR:    baseCPSR,
			reason:      "An instruction at 0x1002 reads PC as 0x1006",
		},
		{
			name:        "ADD writes PC and stays Thumb",
			op:          0,
			rd:          15,
			rs:          8,
			destination: 0x1004,
			source:      3,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   0x1006,
			wantPC:      0x1006,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "ADD PC clears target bit 0 and preserves Thumb state and NZCV",
		},
		{
			name:        "CMP equal",
			op:          1,
			rd:          8,
			rs:          1,
			destination: 5,
			source:      5,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   5,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<Z | CPSR(1)<<C,
			reason:      "Equal operands set Z and C; Rd remains unchanged",
		},
		{
			name:        "CMP unsigned borrow",
			op:          1,
			rd:          1,
			rs:          8,
			destination: 3,
			source:      5,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   3,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<N,
			reason:      "3 - 5 produces -2 with a borrow and no signed overflow",
		},
		{
			name:        "CMP greater",
			op:          1,
			rd:          9,
			rs:          10,
			destination: 10,
			source:      3,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   10,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<C,
			reason:      "10 - 3 is positive with no unsigned borrow",
		},
		{
			name:        "CMP negative minus positive overflow",
			op:          1,
			rd:          8,
			rs:          1,
			destination: 0x80000000,
			source:      1,
			pc:          0x1004,
			wantValue:   0x80000000,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<C | CPSR(1)<<V,
			reason:      "Signed minimum minus 1 overflows; unsigned subtraction has no borrow",
		},
		{
			name:        "CMP positive minus negative overflow",
			op:          1,
			rd:          8,
			rs:          9,
			destination: 0x7FFFFFFF,
			source:      0xFFFFFFFF,
			pc:          0x1004,
			wantValue:   0x7FFFFFFF,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | CPSR(1)<<N | CPSR(1)<<V,
			reason:      "Signed maximum minus -1 overflows and requires an unsigned borrow",
		},
		{
			name:        "CMP reads PC operand",
			op:          1,
			rd:          8,
			rs:          15,
			destination: 0x1006,
			source:      0x1006,
			pc:          0x1006,
			wantValue:   0x1006,
			wantPC:      0x1006,
			wantCPSR:    baseCPSR | CPSR(1)<<Z | CPSR(1)<<C,
			reason:      "PC already contains instruction address plus 4, making the operands equal",
		},
		{
			name:        "MOV low source to high destination",
			op:          2,
			rd:          8,
			rs:          1,
			destination: 0xDEADBEEF,
			source:      0,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   0,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "MOV copies zero and preserves all flags",
		},
		{
			name:        "MOV high source to low destination",
			op:          2,
			rd:          2,
			rs:          12,
			destination: 0,
			source:      0x87654321,
			pc:          0x1004,
			wantValue:   0x87654321,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR,
			reason:      "The source extension bit selects R12; MOV preserves NZCV",
		},
		{
			name:        "MOV same register acts as NOP",
			op:          2,
			rd:          8,
			rs:          8,
			destination: 0x12345678,
			source:      0x12345678,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   0x12345678,
			wantPC:      0x1004,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "MOV R8,R8 preserves the register and CPSR",
		},
		{
			name:        "MOV reads PC",
			op:          2,
			rd:          8,
			rs:          15,
			destination: 0,
			source:      0x1006,
			pc:          0x1006,
			initial:     allFlags,
			wantValue:   0x1006,
			wantPC:      0x1006,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "MOV reads PC as instruction address plus 4",
		},
		{
			name:        "MOV writes PC and stays Thumb",
			op:          2,
			rd:          15,
			rs:          8,
			destination: 0x1004,
			source:      0x08000103,
			pc:          0x1004,
			initial:     allFlags,
			wantValue:   0x08000102,
			wantPC:      0x08000102,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "MOV PC clears target bit 0 and preserves Thumb state",
		},
		{
			name:        "MOV PC to PC branches",
			op:          2,
			rd:          15,
			rs:          15,
			destination: 0x1006,
			source:      0x1006,
			pc:          0x1006,
			initial:     allFlags,
			wantValue:   0x1006,
			wantPC:      0x1006,
			wantCPSR:    baseCPSR | allFlags,
			reason:      "MOV PC,PC targets instruction address plus 4 and stays Thumb",
		},
		{
			name:     "BX low register selects Thumb",
			op:       3,
			rs:       1,
			source:   0x08000103,
			pc:       0x1004,
			initial:  allFlags,
			wantPC:   0x08000102,
			wantCPSR: baseCPSR | allFlags,
			reason:   "Target bit 0 selects Thumb and is cleared from the branch address",
		},
		{
			name:     "BX high register selects ARM",
			op:       3,
			rs:       10,
			source:   0x08000100,
			pc:       0x1004,
			initial:  allFlags,
			wantPC:   0x08000100,
			wantCPSR: (baseCPSR &^ (CPSR(1) << THUMB_CPSR)) | allFlags,
			reason:   "An even target selects ARM while preserving NZCV",
		},
		{
			name:     "BX ARM target clears bit one",
			op:       3,
			rs:       8,
			source:   0x08000102,
			pc:       0x1004,
			wantPC:   0x08000100,
			wantCPSR: baseCPSR &^ (CPSR(1) << THUMB_CPSR),
			reason:   "ARM branch targets are aligned to four bytes",
		},
		{
			name:     "BX LR selects Thumb",
			op:       3,
			rs:       14,
			source:   0x08000201,
			pc:       0x1004,
			wantPC:   0x08000200,
			wantCPSR: baseCPSR,
			reason:   "An odd return address in LR selects Thumb",
		},
		{
			name:     "BX PC switches to ARM",
			op:       3,
			rs:       15,
			source:   0x1006,
			pc:       0x1006,
			initial:  allFlags,
			wantPC:   0x1004,
			wantCPSR: (baseCPSR &^ (CPSR(1) << THUMB_CPSR)) | allFlags,
			reason:   "At instruction address 0x1002, BX PC reads 0x1006 and aligns it to 0x1004",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := CPU{
				Registers: &Registers{},
			}

			// Distinct values help detect writes to the wrong register.
			for index := range c.Registers.Common {
				c.Registers.Common[index] = 0xA0000000 + uint32(index)
			}

			if tt.op != 3 {
				c.Registers.Common[tt.rd] = tt.destination
			}
			c.Registers.Common[tt.rs] = tt.source
			c.Registers.Common[PC] = tt.pc
			c.Registers.CPSR = baseCPSR | tt.initial

			wantRegisters := c.Registers.Common

			switch tt.op {
			case 0, 2:
				wantRegisters[tt.rd] = tt.wantValue
			}
			wantRegisters[PC] = tt.wantPC

			// Bits 9–8 hold the operation.
			// Bit 7 extends Rd, or selects BX/BLX for operation 3.
			// Bit 6 extends Rs.
			opcode := uint16(0x4400) |
				tt.op<<8 |
				(tt.rs&8)<<3 |
				(tt.rs&7)<<3

			if tt.op != 3 {
				opcode |= (tt.rd&8)<<4 | (tt.rd & 7)
			}
			// For BX, bit 7 and bits 2–0 remain zero.

			c.HiRegisterOperations(opcode)

			for index, expected := range wantRegisters {
				got := c.Registers.Common[index]
				if got != expected {
					t.Errorf(
						"R%d mismatch (opcode=%#04x)\nReason: %s; registers outside the instruction's write targets must be preserved\nExpected: %#08x\nGot:      %#08x",
						index, opcode, tt.reason, expected, got,
					)
				}
			}

			flags := []struct {
				name  string
				index CPSRIndex
			}{
				{"N", N},
				{"Z", Z},
				{"C", C},
				{"V", V},
				{"T", THUMB_CPSR},
			}

			for _, flag := range flags {
				expected := uint32(tt.wantCPSR>>flag.index) & 1
				got := c.Registers.GetCPSRBit(flag.index)

				if got != expected {
					t.Errorf(
						"%s flag mismatch\nReason: %s\nExpected: %d\nGot:      %d",
						flag.name, tt.reason, expected, got,
					)
				}
			}

			const checkedBits CPSR = flagMask | CPSR(1)<<THUMB_CPSR
			expectedOther := tt.wantCPSR &^ checkedBits
			gotOther := c.Registers.CPSR &^ checkedBits

			if gotOther != expectedOther {
				t.Errorf(
					"CPSR mismatch\nReason: Bits outside NZCV and T must be preserved\nExpected: %#08x\nGot:      %#08x",
					expectedOther, gotOther,
				)
			}
		})
	}
}

func TestLoadStoreSignExtended(t *testing.T) {
	const (
		base = uint32(EWRAMRegion)
		rd   = 0
		rb   = 1
		ro   = 2

		initialCPSR CPSR = 0x0000003F | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name       string
		op         uint16
		offset     uint32
		initialRd  uint32
		memory     uint16
		wantRd     uint32
		wantMemory uint16
		reason     string
	}{
		{
			name:       "STRH stores low 16 bits",
			op:         0x0,
			offset:     2,
			initialRd:  0xDEADBEEF,
			memory:     0x1234,
			wantRd:     0xDEADBEEF,
			wantMemory: 0xBEEF,
			reason:     "STRH writes the low halfword to Rb + Ro and preserves Rd",
		},
		{
			name:       "STRH aligns odd address",
			op:         0x0,
			offset:     3,
			initialRd:  0xDEADBEEF,
			memory:     0x1234,
			wantRd:     0xDEADBEEF,
			wantMemory: 0xBEEF,
			reason:     "STRH clears address bit 0 before writing the halfword",
		},
		{
			name:       "LDSB loads positive byte",
			op:         0x1,
			initialRd:  base + 4,
			memory:     0x807F,
			wantRd:     0x0000007F,
			wantMemory: 0x807F,
			reason:     "The byte at Rb + Ro is 0x7F and its sign bit is clear",
		},
		{
			name:       "LDSB sign extends negative byte at odd address",
			op:         0x1,
			offset:     1,
			initialRd:  base + 4,
			memory:     0x80AB,
			wantRd:     0xFFFFFF80,
			wantMemory: 0x80AB,
			reason:     "The byte at Rb + Ro is 0x80 and its sign bit is set",
		},
		{
			name:       "LDRH zero extends aligned halfword",
			op:         0x2,
			offset:     2,
			memory:     0xABCD,
			wantRd:     0x0000ABCD,
			wantMemory: 0xABCD,
			reason:     "LDRH clears the upper 16 bits even when halfword bit 15 is set",
		},
		{
			name:       "LDRH rotates at odd address",
			op:         0x2,
			offset:     3,
			memory:     0xABCD,
			wantRd:     0xCD0000AB,
			wantMemory: 0xABCD,
			reason:     "LDRH rotates the zero-extended halfword right by 8 across 32 bits",
		},
		{
			name:       "LDSH sign extends aligned halfword",
			op:         0x3,
			offset:     2,
			memory:     0x8001,
			wantRd:     0xFFFF8001,
			wantMemory: 0x8001,
			reason:     "LDSH copies halfword bit 15 into the upper 16 bits of Rd",
		},
		{
			name:       "LDSH loads signed byte at odd address",
			op:         0x3,
			offset:     3,
			memory:     0x80AB,
			wantRd:     0xFFFFFF80,
			wantMemory: 0x80AB,
			reason:     "At an odd address, LDSH sign extends the addressed byte",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}
			c := CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			for index := range c.Registers.Common {
				c.Registers.Common[index] = 0xA0000000 + uint32(index)
			}
			c.Registers.Common[rd] = tt.initialRd
			c.Registers.Common[rb] = base
			c.Registers.Common[ro] = tt.offset
			c.Registers.CPSR = initialCPSR

			alignedAddr := (base + tt.offset) &^ 1
			c.Bus.Write16(alignedAddr, tt.memory)

			// Both bytes differ from the expected LDSB values.
			// This catches using Rd instead of Rb as the base register.
			c.Bus.Write16(base+4, 0x1111)

			wantRegisters := c.Registers.Common
			wantRegisters[rd] = tt.wantRd

			// Bits 11–10 select the operation.
			// Bits 8–6, 5–3, and 2–0 select Ro, Rb, and Rd.
			opcode := uint16(0x5200) | tt.op<<10 | ro<<6 | rb<<3 | rd
			c.LoadStoreSignExtended(opcode)

			for index, expected := range wantRegisters {
				if got := c.Registers.Common[index]; got != expected {
					t.Errorf(
						"R%d mismatch (opcode=%#04x)\nReason: %s\nExpected: %#08x\nGot:      %#08x",
						index, opcode, tt.reason, expected, got,
					)
				}
			}

			if got := c.Bus.Read16(alignedAddr); got != tt.wantMemory {
				t.Errorf(
					"Memory mismatch at %#08x (opcode=%#04x)\nReason: %s\nExpected: %#04x\nGot:      %#04x",
					alignedAddr, opcode, tt.reason, tt.wantMemory, got,
				)
			}

			if got := c.Registers.CPSR; got != initialCPSR {
				t.Errorf(
					"CPSR mismatch (opcode=%#04x)\nReason: The instruction preserves CPSR\nExpected: %#08x\nGot:      %#08x",
					opcode, initialCPSR, got,
				)
			}
		})
	}
}

func TestLoadStoreRegisterOffset(t *testing.T) {
	const (
		base = uint32(EWRAMRegion)
		rd   = 0
		rb   = 1
		ro   = 2

		decoyAddr = base + 0x40
		decoyWord = uint32(0xCAFEBABE)

		initialCPSR CPSR = 0x0000003F | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name       string
		op         uint32
		offset     uint32
		initialRd  uint32
		memory     uint32
		wantRd     uint32
		wantMemory uint32
		reason     string
	}{
		{
			name:       "STR stores full word",
			op:         0x0,
			offset:     4,
			initialRd:  0xDEADBEEF,
			memory:     0x12345678,
			wantRd:     0xDEADBEEF,
			wantMemory: 0xDEADBEEF,
			reason:     "STR writes all 32 bits of Rd to Rb + Ro and preserves Rd",
		},
		{
			name:       "STR aligns misaligned address",
			op:         0x0,
			offset:     6,
			initialRd:  0xDEADBEEF,
			memory:     0x12345678,
			wantRd:     0xDEADBEEF,
			wantMemory: 0xDEADBEEF,
			reason:     "STR clears address bits 1-0 and writes the unrotated word",
		},
		{
			name:       "STRB stores low byte only",
			op:         0x1,
			offset:     5,
			initialRd:  0xDEADBEEF,
			memory:     0x12345678,
			wantRd:     0xDEADBEEF,
			wantMemory: 0x1234EF78,
			reason:     "STRB writes the low byte of Rd to Rb + Ro and leaves the other three bytes alone",
		},
		{
			name:       "LDR loads aligned word",
			op:         0x2,
			offset:     4,
			initialRd:  decoyAddr,
			memory:     0x12345678,
			wantRd:     0x12345678,
			wantMemory: 0x12345678,
			reason:     "LDR reads the 32-bit word at Rb + Ro",
		},
		{
			name:       "LDR rotates at address+1",
			op:         0x2,
			offset:     5,
			initialRd:  decoyAddr,
			memory:     0x12345678,
			wantRd:     0x78123456,
			wantMemory: 0x12345678,
			reason:     "LDR reads the aligned word and rotates it right by 8",
		},
		{
			name:       "LDR rotates at address+2",
			op:         0x2,
			offset:     6,
			initialRd:  decoyAddr,
			memory:     0x12345678,
			wantRd:     0x56781234,
			wantMemory: 0x12345678,
			reason:     "LDR reads the aligned word and rotates it right by 16",
		},
		{
			name:       "LDR rotates at address+3",
			op:         0x2,
			offset:     7,
			initialRd:  decoyAddr,
			memory:     0x12345678,
			wantRd:     0x34567812,
			wantMemory: 0x12345678,
			reason:     "LDR reads the aligned word and rotates it right by 24",
		},
		{
			name:       "LDRB loads addressed byte",
			op:         0x3,
			offset:     7,
			initialRd:  decoyAddr,
			memory:     0x12345678,
			wantRd:     0x00000012,
			wantMemory: 0x12345678,
			reason:     "The byte at Rb + Ro is 0x12 (little-endian, highest byte of the word)",
		},
		{
			name:       "LDRB zero extends byte with bit 7 set",
			op:         0x3,
			offset:     4,
			initialRd:  decoyAddr,
			memory:     0x12345680,
			wantRd:     0x00000080,
			wantMemory: 0x12345680,
			reason:     "LDRB clears the upper 24 bits and does not sign extend",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}
			c := CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			for index := range c.Registers.Common {
				c.Registers.Common[index] = 0xA0000000 + uint32(index)
			}
			c.Registers.Common[rd] = tt.initialRd
			c.Registers.Common[rb] = base
			c.Registers.Common[ro] = tt.offset
			c.Registers.CPSR = initialCPSR

			c.Bus.Write32(decoyAddr, decoyWord)
			c.Bus.Write32(decoyAddr+4, decoyWord)

			alignedAddr := (base + tt.offset) &^ 3
			c.Bus.Write32(alignedAddr, tt.memory)

			wantRegisters := c.Registers.Common
			wantRegisters[rd] = tt.wantRd

			opcode := uint32(0x5000) | tt.op<<10 | ro<<6 | rb<<3 | rd
			c.LoadStoreWithRegisterOffset(uint16(opcode))

			for index, expected := range wantRegisters {
				if got := c.Registers.Common[index]; got != expected {
					t.Errorf(
						"R%d mismatch (opcode=%#04x)\nReason: %s\nExpected: %#08x\nGot:      %#08x",
						index, opcode, tt.reason, expected, got,
					)
				}
			}

			if got := c.Bus.Read32(alignedAddr); got != tt.wantMemory {
				t.Errorf(
					"Memory mismatch at %#08x (opcode=%#04x)\nReason: %s\nExpected: %#08x\nGot:      %#08x",
					alignedAddr, opcode, tt.reason, tt.wantMemory, got,
				)
			}

			if got := c.Registers.CPSR; got != initialCPSR {
				t.Errorf(
					"CPSR mismatch (opcode=%#04x)\nReason: The instruction preserves CPSR\nExpected: %#08x\nGot:      %#08x",
					opcode, initialCPSR, got,
				)
			}
		})
	}
}

func TestLoadStoreWithImmOffset(t *testing.T) {
	const (
		rd = 0
		rb = 1

		opSTR  = uint16(0b00)
		opLDR  = uint16(0b01)
		opSTRB = uint16(0b10)
		opLDRB = uint16(0b11)

		baseAddr     = uint32(0x02000040)
		sentinel     = uint32(0xAABBCCDD)
		initialCPSR  = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
		initialValue = uint32(0x12345678)
	)

	tests := []struct {
		name       string
		reason     string
		op         uint16
		base       uint32
		offset     uint16
		memory     uint32
		wantValue  uint32
		wantMemory uint32
	}{
		{
			name:       "STR stores full 32-bit word",
			reason:     "STR should store all four bytes from Rd into memory",
			op:         opSTR,
			offset:     0,
			wantMemory: initialValue,
		},
		{
			name:       "STR scales immediate offset by four",
			reason:     "STR immediate offsets should be multiplied by four",
			op:         opSTR,
			offset:     3,
			wantMemory: initialValue,
		},
		{
			name:       "STR maximum immediate offset",
			reason:     "STR should support the maximum 5-bit immediate offset",
			op:         opSTR,
			offset:     31,
			wantMemory: initialValue,
		},
		{
			name:       "STR aligns misaligned address",
			reason:     "STR should clear address bits 1-0 and store the unrotated word",
			op:         opSTR,
			base:       baseAddr + 2,
			offset:     0,
			wantMemory: initialValue,
		},
		{
			name:       "STRB stores only the least significant byte",
			reason:     "STRB should store only the lowest 8 bits of Rd",
			op:         opSTRB,
			offset:     0,
			wantMemory: (sentinel & 0xFFFFFF00) | (initialValue & 0xFF),
		},
		{
			name:       "STRB does not scale immediate offset",
			reason:     "STRB immediate offsets should be used as byte offsets",
			op:         opSTRB,
			offset:     3,
			wantMemory: (sentinel & 0x00FFFFFF) | ((initialValue & 0xFF) << 24),
		},
		{
			name:       "STRB maximum immediate offset",
			reason:     "STRB should support the maximum 5-bit immediate offset",
			op:         opSTRB,
			offset:     31,
			wantMemory: (sentinel & 0x00FFFFFF) | ((initialValue & 0xFF) << 24),
		},
		{
			name:      "LDR loads full 32-bit word",
			reason:    "LDR should load all four bytes from memory into Rd",
			op:        opLDR,
			offset:    0,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR scales immediate offset by four",
			reason:    "LDR immediate offsets should be multiplied by four",
			op:        opLDR,
			offset:    3,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR maximum immediate offset",
			reason:    "LDR should support the maximum 5-bit immediate offset",
			op:        opLDR,
			offset:    31,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR rotates at address+1",
			reason:    "LDR should read the aligned word and rotate it right by 8",
			op:        opLDR,
			base:      baseAddr + 1,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x78123456,
		},
		{
			name:      "LDR rotates at address+2",
			reason:    "LDR should read the aligned word and rotate it right by 16",
			op:        opLDR,
			base:      baseAddr + 2,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x56781234,
		},
		{
			name:      "LDR rotates at address+3",
			reason:    "LDR should read the aligned word and rotate it right by 24",
			op:        opLDR,
			base:      baseAddr + 3,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x34567812,
		},
		{
			name:      "LDRB zero extends loaded byte",
			reason:    "LDRB should zero extend the loaded byte to 32 bits",
			op:        opLDRB,
			offset:    0,
			memory:    0xAB,
			wantValue: 0xAB,
		},
		{
			name:      "LDRB does not scale immediate offset",
			reason:    "LDRB immediate offsets should be used as byte offsets",
			op:        opLDRB,
			offset:    3,
			memory:    0xAB,
			wantValue: 0xAB,
		},
		{
			name:      "LDRB maximum immediate offset",
			reason:    "LDRB should support the maximum 5-bit immediate offset",
			op:        opLDRB,
			offset:    31,
			memory:    0xAB,
			wantValue: 0xAB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}

			c := &CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			base := tt.base
			if base == 0 {
				base = baseAddr
			}

			for i := range c.Registers.Common {
				c.Registers.Common[i] = 0xA0000000 + uint32(i)
			}

			c.Registers.Common[rd] = initialValue
			c.Registers.Common[rb] = base
			c.Registers.CPSR = initialCPSR

			effectiveOffset := uint32(tt.offset)
			if tt.op == opSTR || tt.op == opLDR {
				effectiveOffset <<= 2
			}

			effectiveAddr := base + effectiveOffset
			alignedAddr := effectiveAddr &^ 3

			c.Bus.Write32(alignedAddr, sentinel)

			if tt.op == opLDR {
				c.Bus.Write32(alignedAddr, tt.memory)
			} else if tt.op == opLDRB {
				c.Bus.Write8(effectiveAddr, uint8(tt.memory))
			}

			opcode := uint16(0x6000) |
				(tt.op << 11) |
				(tt.offset << 6) |
				(rb << 3) |
				rd

			memoryBefore := c.Bus.Read32(alignedAddr)

			c.LoadStoreWithImmOffset(opcode)

			for i, got := range c.Registers.Common {
				want := 0xA0000000 + uint32(i)

				if i == rd {
					want = initialValue

					if tt.op == opLDR || tt.op == opLDRB {
						want = tt.wantValue
					}
				}

				if i == rb {
					want = base
				}

				if got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			gotMemory := c.Bus.Read32(alignedAddr)

			if tt.op == opSTR || tt.op == opSTRB {
				if gotMemory != tt.wantMemory {
					t.Errorf(
						"Reason: %s\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, alignedAddr, opcode, tt.wantMemory, gotMemory,
					)
				}
			} else if gotMemory != memoryBefore {
				t.Errorf(
					"Reason: %s\nMemory should remain unchanged at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, alignedAddr, opcode, memoryBefore, gotMemory,
				)
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestLoadStoreHalfWord(t *testing.T) {
	const (
		rd = 0
		rb = 1

		opSTRH = uint16(0b0)
		opLDRH = uint16(0b1)

		baseAddr     = uint32(0x02000040)
		sentinel     = uint32(0xAABBCCDD)
		initialCPSR  = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
		initialValue = uint32(0x12345678)
	)

	tests := []struct {
		name       string
		reason     string
		op         uint16
		base       uint32
		offset     uint16
		memory     uint16
		wantValue  uint32
		wantMemory uint32
	}{
		{
			name:       "STRH stores low halfword",
			reason:     "STRH should store only the lowest 16 bits of Rd",
			op:         opSTRH,
			offset:     0,
			wantMemory: (sentinel & 0xFFFF0000) | (initialValue & 0xFFFF),
		},
		{
			name:       "STRH scales immediate offset by two",
			reason:     "STRH immediate offsets should be multiplied by two",
			op:         opSTRH,
			offset:     1,
			wantMemory: (sentinel & 0x0000FFFF) | ((initialValue & 0xFFFF) << 16),
		},
		{
			name:       "STRH maximum immediate offset",
			reason:     "STRH should support the maximum 5-bit immediate offset (62 bytes)",
			op:         opSTRH,
			offset:     31,
			wantMemory: (sentinel & 0x0000FFFF) | ((initialValue & 0xFFFF) << 16),
		},
		{
			name:       "STRH aligns odd address",
			reason:     "STRH should clear address bit 0 before writing the halfword",
			op:         opSTRH,
			base:       baseAddr + 1,
			offset:     0,
			wantMemory: (sentinel & 0xFFFF0000) | (initialValue & 0xFFFF),
		},
		{
			name:      "LDRH zero extends loaded halfword",
			reason:    "LDRH should clear the upper 16 bits even when halfword bit 15 is set",
			op:        opLDRH,
			offset:    0,
			memory:    0xABCD,
			wantValue: 0x0000ABCD,
		},
		{
			name:      "LDRH scales immediate offset by two",
			reason:    "LDRH immediate offsets should be multiplied by two",
			op:        opLDRH,
			offset:    1,
			memory:    0xABCD,
			wantValue: 0x0000ABCD,
		},
		{
			name:      "LDRH maximum immediate offset",
			reason:    "LDRH should support the maximum 5-bit immediate offset (62 bytes)",
			op:        opLDRH,
			offset:    31,
			memory:    0xABCD,
			wantValue: 0x0000ABCD,
		},
		{
			name:      "LDRH rotates at odd address",
			reason:    "LDRH should read the aligned halfword and rotate it right by 8 across 32 bits",
			op:        opLDRH,
			base:      baseAddr + 1,
			offset:    0,
			memory:    0xABCD,
			wantValue: 0xCD0000AB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}

			c := &CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			base := tt.base
			if base == 0 {
				base = baseAddr
			}

			for i := range c.Registers.Common {
				c.Registers.Common[i] = 0xA0000000 + uint32(i)
			}

			c.Registers.Common[rd] = initialValue
			c.Registers.Common[rb] = base
			c.Registers.CPSR = initialCPSR

			effectiveAddr := base + uint32(tt.offset)<<1
			halfwordAddr := effectiveAddr &^ 1
			alignedAddr := effectiveAddr &^ 3

			c.Bus.Write32(alignedAddr, sentinel)

			if tt.op == opLDRH {
				c.Bus.Write16(halfwordAddr, tt.memory)
			}

			opcode := uint16(0x8000) |
				(tt.op << 11) |
				(tt.offset << 6) |
				(rb << 3) |
				rd

			memoryBefore := c.Bus.Read32(alignedAddr)

			c.LoadStoreHalfWord(opcode)

			for i, got := range c.Registers.Common {
				want := 0xA0000000 + uint32(i)

				if i == rd {
					want = initialValue

					if tt.op == opLDRH {
						want = tt.wantValue
					}
				}

				if i == rb {
					want = base
				}

				if got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			gotMemory := c.Bus.Read32(alignedAddr)

			if tt.op == opSTRH {
				if gotMemory != tt.wantMemory {
					t.Errorf(
						"Reason: %s\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, alignedAddr, opcode, tt.wantMemory, gotMemory,
					)
				}
			} else if gotMemory != memoryBefore {
				t.Errorf(
					"Reason: %s\nMemory should remain unchanged at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, alignedAddr, opcode, memoryBefore, gotMemory,
				)
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestLoadStoreSPRelative(t *testing.T) {
	const (
		rd = 3
		sp = 13

		opSTR = uint16(0b0)
		opLDR = uint16(0b1)

		baseSP       = uint32(0x02000100)
		sentinel     = uint32(0xAABBCCDD)
		initialCPSR  = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
		initialValue = uint32(0x12345678)
	)

	tests := []struct {
		name       string
		reason     string
		op         uint16
		sp         uint32
		offset     uint16
		memory     uint32
		wantValue  uint32
		wantMemory uint32
	}{
		{
			name:       "STR stores full 32-bit word",
			reason:     "STR should store all four bytes from Rd at SP + nn",
			op:         opSTR,
			offset:     0,
			wantMemory: initialValue,
		},
		{
			name:       "STR scales immediate offset by four",
			reason:     "STR SP-relative offsets should be multiplied by four",
			op:         opSTR,
			offset:     1,
			wantMemory: initialValue,
		},
		{
			name:       "STR maximum immediate offset",
			reason:     "STR should support the maximum 8-bit immediate offset (1020 bytes)",
			op:         opSTR,
			offset:     255,
			wantMemory: initialValue,
		},
		{
			name:       "STR aligns misaligned SP",
			reason:     "STR should clear address bits 1-0 and store the unrotated word",
			op:         opSTR,
			sp:         baseSP + 2,
			offset:     0,
			wantMemory: initialValue,
		},
		{
			name:      "LDR loads full 32-bit word",
			reason:    "LDR should load all four bytes at SP + nn into Rd",
			op:        opLDR,
			offset:    0,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR scales immediate offset by four",
			reason:    "LDR SP-relative offsets should be multiplied by four",
			op:        opLDR,
			offset:    1,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR maximum immediate offset",
			reason:    "LDR should support the maximum 8-bit immediate offset (1020 bytes)",
			op:        opLDR,
			offset:    255,
			memory:    0xDEADBEEF,
			wantValue: 0xDEADBEEF,
		},
		{
			name:      "LDR rotates at address+1",
			reason:    "LDR should read the aligned word and rotate it right by 8",
			op:        opLDR,
			sp:        baseSP + 1,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x78123456,
		},
		{
			name:      "LDR rotates at address+2",
			reason:    "LDR should read the aligned word and rotate it right by 16",
			op:        opLDR,
			sp:        baseSP + 2,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x56781234,
		},
		{
			name:      "LDR rotates at address+3",
			reason:    "LDR should read the aligned word and rotate it right by 24",
			op:        opLDR,
			sp:        baseSP + 3,
			offset:    0,
			memory:    0x12345678,
			wantValue: 0x34567812,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}

			c := &CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			spValue := tt.sp
			if spValue == 0 {
				spValue = baseSP
			}

			for i := range c.Registers.Common {
				c.Registers.Common[i] = 0xA0000000 + uint32(i)
			}

			c.Registers.Common[rd] = initialValue
			c.Registers.Common[sp] = spValue
			c.Registers.CPSR = initialCPSR

			effectiveAddr := spValue + uint32(tt.offset)<<2
			alignedAddr := effectiveAddr &^ 3

			c.Bus.Write32(alignedAddr, sentinel)

			if tt.op == opLDR {
				c.Bus.Write32(alignedAddr, tt.memory)
			}

			opcode := uint16(0x9000) |
				(tt.op << 11) |
				(rd << 8) |
				tt.offset

			memoryBefore := c.Bus.Read32(alignedAddr)

			c.LoadStoreSPRelative(opcode)

			for i, got := range c.Registers.Common {
				want := 0xA0000000 + uint32(i)

				if i == rd {
					want = initialValue

					if tt.op == opLDR {
						want = tt.wantValue
					}
				}

				if i == sp {
					want = spValue
				}

				if got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			gotMemory := c.Bus.Read32(alignedAddr)

			if tt.op == opSTR {
				if gotMemory != tt.wantMemory {
					t.Errorf(
						"Reason: %s\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, alignedAddr, opcode, tt.wantMemory, gotMemory,
					)
				}
			} else if gotMemory != memoryBefore {
				t.Errorf(
					"Reason: %s\nMemory should remain unchanged at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, alignedAddr, opcode, memoryBefore, gotMemory,
				)
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestGetRelativeAddress(t *testing.T) {
	const (
		rd = 5
		sp = 13
		pc = 15

		pcLead = uint32(4)

		opPC = uint16(0b0)
		opSP = uint16(0b1)

		defaultInstrAddr = uint32(0x08000100)
		defaultSP        = uint32(0x03007F00)
		initialCPSR      = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
		initialValue     = uint32(0x12345678)
	)

	tests := []struct {
		name      string
		reason    string
		op        uint16
		instrAddr uint32
		sp        uint32
		field     uint16
		wantValue uint32
	}{
		{
			name:      "ADD PC uses instruction address plus four",
			reason:    "Rd should be ($+4) when nn is zero and $+4 is already word aligned",
			op:        opPC,
			instrAddr: 0x08000100,
			field:     0,
			wantValue: 0x08000104,
		},
		{
			name:      "ADD PC clears bit 1 of PC",
			reason:    "Rd should be (($+4) AND NOT 2) when $ is not word aligned",
			op:        opPC,
			instrAddr: 0x08000102,
			field:     0,
			wantValue: 0x08000104,
		},
		{
			name:      "ADD PC scales immediate offset by four",
			reason:    "The 8-bit field should be multiplied by four",
			op:        opPC,
			instrAddr: 0x08000100,
			field:     1,
			wantValue: 0x08000108,
		},
		{
			name:      "ADD PC maximum immediate offset",
			reason:    "The maximum offset is 255 * 4 = 1020, added to the word-aligned PC",
			op:        opPC,
			instrAddr: 0x08000102,
			field:     255,
			wantValue: 0x08000500,
		},
		{
			name:      "ADD SP with zero offset",
			reason:    "Rd should equal SP when nn is zero",
			op:        opSP,
			sp:        0x03007F00,
			field:     0,
			wantValue: 0x03007F00,
		},
		{
			name:      "ADD SP scales immediate offset by four",
			reason:    "The 8-bit field should be multiplied by four",
			op:        opSP,
			sp:        0x03007F00,
			field:     1,
			wantValue: 0x03007F04,
		},
		{
			name:      "ADD SP maximum immediate offset",
			reason:    "The maximum offset is 255 * 4 = 1020",
			op:        opSP,
			sp:        0x03007F00,
			field:     255,
			wantValue: 0x030082FC,
		},
		{
			name:      "ADD SP does not align SP",
			reason:    "Only the PC form clears bit 1; the SP form uses SP as-is",
			op:        opSP,
			sp:        0x03007F02,
			field:     1,
			wantValue: 0x03007F06,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}

			c := &CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			instrAddr := tt.instrAddr
			if instrAddr == 0 {
				instrAddr = defaultInstrAddr
			}

			spValue := tt.sp
			if spValue == 0 {
				spValue = defaultSP
			}

			for i := range c.Registers.Common {
				c.Registers.Common[i] = 0xA0000000 + uint32(i)
			}

			c.Registers.Common[rd] = initialValue
			c.Registers.Common[sp] = spValue
			c.Registers.Common[pc] = instrAddr + pcLead
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[rd] = tt.wantValue

			opcode := uint16(0xA000) |
				(tt.op << 11) |
				(rd << 8) |
				tt.field

			c.GetRelativeAddress(opcode)

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestAddOffsetToSP(t *testing.T) {
	const (
		sp = 13

		signAdd = uint16(0b0)
		signSub = uint16(0b1)

		defaultSP   = uint32(0x03007F00)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name   string
		reason string
		sign   uint16
		sp     uint32
		field  uint16
		wantSP uint32
	}{
		{
			name:   "ADD SP zero offset",
			reason: "SP should be unchanged when nn is zero",
			sign:   signAdd,
			field:  0,
			wantSP: 0x03007F00,
		},
		{
			name:   "ADD SP scales immediate offset by four",
			reason: "The 7-bit field should be multiplied by four",
			sign:   signAdd,
			field:  1,
			wantSP: 0x03007F04,
		},
		{
			name:   "ADD SP maximum immediate offset",
			reason: "The maximum offset is 127 * 4 = 508",
			sign:   signAdd,
			field:  127,
			wantSP: 0x030080FC,
		},
		{
			name:   "SUB SP scales immediate offset by four",
			reason: "Bit 7 set should subtract the scaled offset from SP",
			sign:   signSub,
			field:  1,
			wantSP: 0x03007EFC,
		},
		{
			name:   "SUB SP maximum immediate offset",
			reason: "Bit 7 set should subtract the maximum offset of 508 from SP",
			sign:   signSub,
			field:  127,
			wantSP: 0x03007D04,
		},
		{
			name:   "SUB SP zero offset",
			reason: "SP should be unchanged when nn is zero, even with bit 7 set",
			sign:   signSub,
			field:  0,
			wantSP: 0x03007F00,
		},
		{
			name:   "ADD SP does not align SP",
			reason: "The offset is added to SP as-is, without clearing any bits",
			sign:   signAdd,
			sp:     0x03007F02,
			field:  1,
			wantSP: 0x03007F06,
		},
		{
			name:   "SUB SP wraps below zero without changing flags",
			reason: "SP should wrap around modulo 2^32 and CPSR should not change",
			sign:   signSub,
			sp:     0x00000004,
			field:  2,
			wantSP: 0xFFFFFFFC,
		},
		{
			name:   "ADD SP wraps above 2^32 without changing flags",
			reason: "SP should wrap around modulo 2^32 and CPSR should not change",
			sign:   signAdd,
			sp:     0xFFFFFFFC,
			field:  2,
			wantSP: 0x00000004,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := &Memory{
				EWRam: make([]byte, 256*1024),
			}

			c := &CPU{
				Memory:    memory,
				Registers: &Registers{},
				Bus:       NewBus(memory),
			}

			spValue := tt.sp
			if spValue == 0 {
				spValue = defaultSP
			}

			for i := range c.Registers.Common {
				c.Registers.Common[i] = 0xA0000000 + uint32(i)
			}

			c.Registers.Common[sp] = spValue
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[sp] = tt.wantSP

			opcode := uint16(0xB000) |
				(tt.sign << 7) |
				tt.field

			c.AddOffsetToStackPointer(opcode)

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestPushPopRegisters(t *testing.T) {
	const (
		sp = 13
		lr = 14
		pc = 15

		opPUSH = uint16(0b0)
		opPOP  = uint16(0b1)

		baseSP      = uint32(0x03007F00)
		sentinel    = uint32(0xAABBCCDD)
		savedLR     = uint32(0x08000105)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	regValue := func(i int) uint32 {
		return 0xC0DE0000 + uint32(i)
	}

	tests := []struct {
		name      string
		reason    string
		op        uint16
		pclr      uint16
		rlist     uint16
		stack     []uint32
		wantSP    uint32
		wantRegs  map[int]uint32
		wantStack []uint32
	}{
		{
			name:      "PUSH single low register",
			reason:    "PUSH {R0} should lower SP by 4 and store R0 at the new SP",
			op:        opPUSH,
			rlist:     0x01,
			wantSP:    baseSP - 4,
			wantStack: []uint32{regValue(0)},
		},
		{
			name:      "PUSH single high register",
			reason:    "PUSH {R7} should store R7, which catches a reversed Rlist bit order",
			op:        opPUSH,
			rlist:     0x80,
			wantSP:    baseSP - 4,
			wantStack: []uint32{regValue(7)},
		},
		{
			name:      "PUSH stores lowest register at lowest address",
			reason:    "PUSH {R0,R2} should store R0 at SP and R2 at SP+4",
			op:        opPUSH,
			rlist:     0x05,
			wantSP:    baseSP - 8,
			wantStack: []uint32{regValue(0), regValue(2)},
		},
		{
			name:   "PUSH all low registers",
			reason: "PUSH {R0-R7} should lower SP by 32 and store R0..R7 in increasing address order",
			op:     opPUSH,
			rlist:  0xFF,
			wantSP: baseSP - 32,
			wantStack: []uint32{
				regValue(0), regValue(1), regValue(2), regValue(3),
				regValue(4), regValue(5), regValue(6), regValue(7),
			},
		},
		{
			name:      "PUSH LR only",
			reason:    "PUSH {LR} should lower SP by 4 and store LR",
			op:        opPUSH,
			pclr:      1,
			rlist:     0x00,
			wantSP:    baseSP - 4,
			wantStack: []uint32{savedLR},
		},
		{
			name:      "PUSH registers and LR",
			reason:    "PUSH {R0,R2,LR} should store LR at the highest address, after R0 and R2",
			op:        opPUSH,
			pclr:      1,
			rlist:     0x05,
			wantSP:    baseSP - 12,
			wantStack: []uint32{regValue(0), regValue(2), savedLR},
		},
		{
			name:      "PUSH typical function prologue",
			reason:    "PUSH {R4,R5,LR} should store R4 at SP, R5 at SP+4, LR at SP+8",
			op:        opPUSH,
			pclr:      1,
			rlist:     0x30,
			wantSP:    baseSP - 12,
			wantStack: []uint32{regValue(4), regValue(5), savedLR},
		},
		{
			name:     "POP single low register",
			reason:   "POP {R0} should load R0 from SP and raise SP by 4",
			op:       opPOP,
			rlist:    0x01,
			stack:    []uint32{0x11111111},
			wantSP:   baseSP + 4,
			wantRegs: map[int]uint32{0: 0x11111111},
		},
		{
			name:     "POP single high register",
			reason:   "POP {R7} should load R7, which catches a reversed Rlist bit order",
			op:       opPOP,
			rlist:    0x80,
			stack:    []uint32{0x77777777},
			wantSP:   baseSP + 4,
			wantRegs: map[int]uint32{7: 0x77777777},
		},
		{
			name:     "POP loads lowest register from lowest address",
			reason:   "POP {R0,R2} should load R0 from SP and R2 from SP+4",
			op:       opPOP,
			rlist:    0x05,
			stack:    []uint32{0x11111111, 0x22222222},
			wantSP:   baseSP + 8,
			wantRegs: map[int]uint32{0: 0x11111111, 2: 0x22222222},
		},
		{
			name:   "POP all low registers",
			reason: "POP {R0-R7} should load R0..R7 in increasing address order and raise SP by 32",
			op:     opPOP,
			rlist:  0xFF,
			stack: []uint32{
				0xF0000000, 0xF0000001, 0xF0000002, 0xF0000003,
				0xF0000004, 0xF0000005, 0xF0000006, 0xF0000007,
			},
			wantSP: baseSP + 32,
			wantRegs: map[int]uint32{
				0: 0xF0000000, 1: 0xF0000001, 2: 0xF0000002, 3: 0xF0000003,
				4: 0xF0000004, 5: 0xF0000005, 6: 0xF0000006, 7: 0xF0000007,
			},
		},
		{
			name:     "POP typical function epilogue",
			reason:   "POP {R4,R5,PC} should load R4, R5, then PC with bit 0 cleared",
			op:       opPOP,
			pclr:     1,
			rlist:    0x30,
			stack:    []uint32{0x44444444, 0x55555555, savedLR},
			wantSP:   baseSP + 12,
			wantRegs: map[int]uint32{4: 0x44444444, 5: 0x55555555, pc: savedLR &^ 1},
		},
		{
			name:     "POP PC clears bit 0",
			reason:   "POP {PC} should clear bit 0 of the loaded address and stay in THUMB state",
			op:       opPOP,
			pclr:     1,
			rlist:    0x00,
			stack:    []uint32{savedLR},
			wantSP:   baseSP + 4,
			wantRegs: map[int]uint32{pc: savedLR &^ 1},
		},
		{
			name:     "POP PC with even address",
			reason:   "POP {PC} should load an even address unchanged",
			op:       opPOP,
			pclr:     1,
			rlist:    0x00,
			stack:    []uint32{0x08000200},
			wantSP:   baseSP + 4,
			wantRegs: map[int]uint32{pc: 0x08000200},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			for i := 0; i < 8; i++ {
				c.Registers.Common[i] = regValue(i)
			}
			c.Registers.Common[lr] = savedLR
			c.Registers.Common[sp] = baseSP
			c.Registers.CPSR = initialCPSR

			for addr := baseSP - 0x40; addr <= baseSP+0x40; addr += 4 {
				c.Bus.Write32(addr, sentinel)
			}
			for i, v := range tt.stack {
				c.Bus.Write32(baseSP+uint32(i)*4, v)
			}

			wantRegisters := c.Registers.Common
			for r, v := range tt.wantRegs {
				wantRegisters[r] = v
			}
			wantRegisters[sp] = tt.wantSP

			opcode := uint16(0xB400) |
				(tt.op << 11) |
				(tt.pclr << 8) |
				tt.rlist

			c.PushPopRegisters(opcode)

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if tt.op == opPUSH {
				for i, want := range tt.wantStack {
					addr := tt.wantSP + uint32(i)*4
					if got := c.Bus.Read32(addr); got != want {
						t.Errorf(
							"Reason: %s\nStack mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
							tt.reason, addr, opcode, want, got,
						)
					}
				}

				if got := c.Bus.Read32(baseSP); got != sentinel {
					t.Errorf(
						"Reason: PUSH should not overwrite the word at the old SP\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						baseSP, opcode, sentinel, got,
					)
				}

				below := tt.wantSP - 4
				if got := c.Bus.Read32(below); got != sentinel {
					t.Errorf(
						"Reason: PUSH should not write below the new SP\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						below, opcode, sentinel, got,
					)
				}
			} else {
				for i, want := range tt.stack {
					addr := baseSP + uint32(i)*4
					if got := c.Bus.Read32(addr); got != want {
						t.Errorf(
							"Reason: POP should not modify memory\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
							addr, opcode, want, got,
						)
					}
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestMultipleLoadStore(t *testing.T) {
	const (
		opSTMIA = uint16(0b0)
		opLDMIA = uint16(0b1)

		baseAddr    = uint32(0x02000100)
		sentinel    = uint32(0xAABBCCDD)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	regValue := func(i int) uint32 {
		return 0xC0DE0000 + uint32(i)
	}

	tests := []struct {
		name       string
		reason     string
		op         uint16
		rb         int
		rlist      uint16
		memory     []uint32
		wantRb     uint32
		wantRegs   map[int]uint32
		wantMemory []uint32
	}{
		{
			name:       "STMIA single low register",
			reason:     "STMIA R6!,{R0} should store R0 at Rb and add 4 to Rb",
			op:         opSTMIA,
			rb:         6,
			rlist:      0x01,
			wantRb:     baseAddr + 4,
			wantMemory: []uint32{regValue(0)},
		},
		{
			name:       "STMIA single high register",
			reason:     "STMIA R6!,{R7} should store R7, which catches a reversed Rlist bit order",
			op:         opSTMIA,
			rb:         6,
			rlist:      0x80,
			wantRb:     baseAddr + 4,
			wantMemory: []uint32{regValue(7)},
		},
		{
			name:       "STMIA stores upward from Rb",
			reason:     "STMIA R6!,{R0,R2} should store R0 at Rb and R2 at Rb+4",
			op:         opSTMIA,
			rb:         6,
			rlist:      0x05,
			wantRb:     baseAddr + 8,
			wantMemory: []uint32{regValue(0), regValue(2)},
		},
		{
			name:   "STMIA all registers except Rb",
			reason: "STMIA R6!,{R0-R5,R7} should store seven words in register order",
			op:     opSTMIA,
			rb:     6,
			rlist:  0xBF,
			wantRb: baseAddr + 28,
			wantMemory: []uint32{
				regValue(0), regValue(1), regValue(2), regValue(3),
				regValue(4), regValue(5), regValue(7),
			},
		},
		{
			name:       "STMIA uses a low Rb",
			reason:     "STMIA R0!,{R1,R2} should read the base from R0, which catches a fixed base register",
			op:         opSTMIA,
			rb:         0,
			rlist:      0x06,
			wantRb:     baseAddr + 8,
			wantMemory: []uint32{regValue(1), regValue(2)},
		},
		{
			name:       "STMIA Rb first in list stores old base",
			reason:     "When Rb is the lowest register in Rlist, STMIA stores the original Rb value",
			op:         opSTMIA,
			rb:         1,
			rlist:      0x06,
			wantRb:     baseAddr + 8,
			wantMemory: []uint32{baseAddr, regValue(2)},
		},
		{
			name:       "STMIA Rb not first in list stores new base",
			reason:     "When Rb is in Rlist but not the lowest register, ARMv4 STMIA stores the updated Rb value",
			op:         opSTMIA,
			rb:         1,
			rlist:      0x03,
			wantRb:     baseAddr + 8,
			wantMemory: []uint32{regValue(0), baseAddr + 8},
		},
		{
			name:     "LDMIA single low register",
			reason:   "LDMIA R6!,{R0} should load R0 from Rb and add 4 to Rb",
			op:       opLDMIA,
			rb:       6,
			rlist:    0x01,
			memory:   []uint32{0x11111111},
			wantRb:   baseAddr + 4,
			wantRegs: map[int]uint32{0: 0x11111111},
		},
		{
			name:     "LDMIA single high register",
			reason:   "LDMIA R6!,{R7} should load R7, which catches a reversed Rlist bit order",
			op:       opLDMIA,
			rb:       6,
			rlist:    0x80,
			memory:   []uint32{0x77777777},
			wantRb:   baseAddr + 4,
			wantRegs: map[int]uint32{7: 0x77777777},
		},
		{
			name:     "LDMIA loads upward from Rb",
			reason:   "LDMIA R6!,{R0,R2} should load R0 from Rb and R2 from Rb+4",
			op:       opLDMIA,
			rb:       6,
			rlist:    0x05,
			memory:   []uint32{0x11111111, 0x22222222},
			wantRb:   baseAddr + 8,
			wantRegs: map[int]uint32{0: 0x11111111, 2: 0x22222222},
		},
		{
			name:   "LDMIA all registers except Rb",
			reason: "LDMIA R6!,{R0-R5,R7} should load seven words in register order",
			op:     opLDMIA,
			rb:     6,
			rlist:  0xBF,
			memory: []uint32{
				0xF0000000, 0xF0000001, 0xF0000002, 0xF0000003,
				0xF0000004, 0xF0000005, 0xF0000007,
			},
			wantRb: baseAddr + 28,
			wantRegs: map[int]uint32{
				0: 0xF0000000, 1: 0xF0000001, 2: 0xF0000002, 3: 0xF0000003,
				4: 0xF0000004, 5: 0xF0000005, 7: 0xF0000007,
			},
		},
		{
			name:     "LDMIA Rb in list skips write-back",
			reason:   "When Rb is in Rlist, LDMIA keeps the loaded value in Rb instead of writing back the final address",
			op:       opLDMIA,
			rb:       1,
			rlist:    0x03,
			memory:   []uint32{0x11111111, 0x22222222},
			wantRb:   0x22222222,
			wantRegs: map[int]uint32{0: 0x11111111},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			for i := 0; i < 8; i++ {
				c.Registers.Common[i] = regValue(i)
			}
			c.Registers.Common[tt.rb] = baseAddr
			c.Registers.CPSR = initialCPSR

			for addr := baseAddr - 0x20; addr <= baseAddr+0x40; addr += 4 {
				c.Bus.Write32(addr, sentinel)
			}
			for i, v := range tt.memory {
				c.Bus.Write32(baseAddr+uint32(i)*4, v)
			}

			wantRegisters := c.Registers.Common
			wantRegisters[tt.rb] = tt.wantRb
			for r, v := range tt.wantRegs {
				wantRegisters[r] = v
			}

			opcode := uint16(0xC000) |
				(tt.op << 11) |
				(uint16(tt.rb) << 8) |
				tt.rlist

			c.MultipleLoadStore(opcode)

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if tt.op == opSTMIA {
				for i, want := range tt.wantMemory {
					addr := baseAddr + uint32(i)*4
					if got := c.Bus.Read32(addr); got != want {
						t.Errorf(
							"Reason: %s\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
							tt.reason, addr, opcode, want, got,
						)
					}
				}

				before := baseAddr - 4
				if got := c.Bus.Read32(before); got != sentinel {
					t.Errorf(
						"Reason: STMIA should not write below Rb\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						before, opcode, sentinel, got,
					)
				}

				after := baseAddr + uint32(len(tt.wantMemory))*4
				if got := c.Bus.Read32(after); got != sentinel {
					t.Errorf(
						"Reason: STMIA should not write past the last register\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						after, opcode, sentinel, got,
					)
				}
			} else {
				for i, want := range tt.memory {
					addr := baseAddr + uint32(i)*4
					if got := c.Bus.Read32(addr); got != want {
						t.Errorf(
							"Reason: LDMIA should not modify memory\nMemory mismatch at %#08X (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
							addr, opcode, want, got,
						)
					}
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestConditionalBranch(t *testing.T) {
	const (
		pc = 15

		pcLead    = uint32(4)
		instrAddr = uint32(0x08000200)

		flagN = uint32(0b1000)
		flagZ = uint32(0b0100)
		flagC = uint32(0b0010)
		flagV = uint32(0b0001)

		defaultOffset     = uint16(0x10)
		defaultByteOffset = int32(32)
	)

	run := func(t *testing.T, reason string, cond uint16, nzcv uint32, offset uint16, byteOffset int32, taken bool) {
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
		c.Registers.Common[pc] = instrAddr + pcLead

		initialCPSR := CPSR(0x0000003F) | CPSR(nzcv<<28)
		c.Registers.CPSR = initialCPSR

		wantRegisters := c.Registers.Common
		if taken {
			wantRegisters[pc] = instrAddr + 4 + uint32(byteOffset)
		}

		opcode := uint16(0xD000) |
			(cond << 8) |
			offset

		c.ConditionalBranch(opcode)

		for i, want := range wantRegisters {
			if got := c.Registers.Common[i]; got != want {
				t.Errorf(
					"Reason: %s\nRegister R%d mismatch (opcode=%#04x, NZCV=%04b)\nExpected: %#08X\nGot:      %#08X",
					reason, i, opcode, nzcv, want, got,
				)
			}
		}

		if c.Registers.CPSR != initialCPSR {
			t.Errorf(
				"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
				reason, opcode, initialCPSR, c.Registers.CPSR,
			)
		}
	}

	conditionTests := []struct {
		name   string
		reason string
		cond   uint16
		nzcv   uint32
		taken  bool
	}{
		{"BEQ taken when Z set", "BEQ branches when Z=1", 0x0, flagZ, true},
		{"BEQ not taken when Z clear", "BEQ does not branch when Z=0", 0x0, 0, false},

		{"BNE taken when Z clear", "BNE branches when Z=0", 0x1, 0, true},
		{"BNE not taken when Z set", "BNE does not branch when Z=1", 0x1, flagZ, false},

		{"BCS taken when C set", "BCS branches when C=1", 0x2, flagC, true},
		{"BCS not taken when C clear", "BCS does not branch when C=0", 0x2, 0, false},

		{"BCC taken when C clear", "BCC branches when C=0", 0x3, 0, true},
		{"BCC not taken when C set", "BCC does not branch when C=1", 0x3, flagC, false},

		{"BMI taken when N set", "BMI branches when N=1", 0x4, flagN, true},
		{"BMI not taken when N clear", "BMI does not branch when N=0", 0x4, 0, false},

		{"BPL taken when N clear", "BPL branches when N=0", 0x5, 0, true},
		{"BPL not taken when N set", "BPL does not branch when N=1", 0x5, flagN, false},

		{"BVS taken when V set", "BVS branches when V=1", 0x6, flagV, true},
		{"BVS not taken when V clear", "BVS does not branch when V=0", 0x6, 0, false},

		{"BVC taken when V clear", "BVC branches when V=0", 0x7, 0, true},
		{"BVC not taken when V set", "BVC does not branch when V=1", 0x7, flagV, false},

		{"BHI taken when C set and Z clear", "BHI branches when C=1 and Z=0", 0x8, flagC, true},
		{"BHI not taken when Z set", "BHI does not branch when Z=1, even with C=1", 0x8, flagC | flagZ, false},
		{"BHI not taken when C clear", "BHI does not branch when C=0", 0x8, 0, false},

		{"BLS taken when C clear", "BLS branches when C=0", 0x9, 0, true},
		{"BLS taken when Z set", "BLS branches when Z=1, even with C=1", 0x9, flagC | flagZ, true},
		{"BLS not taken when C set and Z clear", "BLS does not branch when C=1 and Z=0", 0x9, flagC, false},

		{"BGE taken when N and V both set", "BGE branches when N=V (both 1)", 0xA, flagN | flagV, true},
		{"BGE taken when N and V both clear", "BGE branches when N=V (both 0)", 0xA, 0, true},
		{"BGE not taken when N differs from V", "BGE does not branch when N!=V", 0xA, flagN, false},

		{"BLT taken when N set and V clear", "BLT branches when N!=V", 0xB, flagN, true},
		{"BLT taken when N clear and V set", "BLT branches when N!=V", 0xB, flagV, true},
		{"BLT not taken when N equals V", "BLT does not branch when N=V", 0xB, flagN | flagV, false},

		{"BGT taken when Z clear and N equals V", "BGT branches when Z=0 and N=V", 0xC, flagN | flagV, true},
		{"BGT not taken when Z set", "BGT does not branch when Z=1, even with N=V", 0xC, flagZ, false},
		{"BGT not taken when N differs from V", "BGT does not branch when N!=V", 0xC, flagV, false},

		{"BLE taken when Z set", "BLE branches when Z=1, even with N=V", 0xD, flagZ, true},
		{"BLE taken when N differs from V", "BLE branches when N!=V", 0xD, flagN, true},
		{"BLE not taken when Z clear and N equals V", "BLE does not branch when Z=0 and N=V", 0xD, 0, false},
	}

	for _, tt := range conditionTests {
		t.Run(tt.name, func(t *testing.T) {
			run(t, tt.reason, tt.cond, tt.nzcv, defaultOffset, defaultByteOffset, tt.taken)
		})
	}

	offsetTests := []struct {
		name       string
		reason     string
		offset     uint16
		byteOffset int32
	}{
		{"Offset zero", "An offset of 0 branches to PC itself ($+4)", 0x00, 0},
		{"Small forward offset", "Offset 3 should branch 6 bytes past PC", 0x03, 6},
		{"Small backward offset", "Offset 0xFF is -1 and should branch 2 bytes before PC", 0xFF, -2},
		{"Maximum forward offset", "Offset 0x7F is +127 and should branch 254 bytes past PC", 0x7F, 254},
		{"Maximum backward offset", "Offset 0x80 is -128 and should branch 256 bytes before PC", 0x80, -256},
	}

	for _, tt := range offsetTests {
		t.Run(tt.name, func(t *testing.T) {
			run(t, tt.reason, 0x0, flagZ, tt.offset, tt.byteOffset, true)
		})
	}
}

func TestUnconditionalBranch(t *testing.T) {
	const (
		pc = 15

		pcLead    = uint32(4)
		instrAddr = uint32(0x08000800)

		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name       string
		reason     string
		offset     uint16
		byteOffset int32
	}{
		{
			name:       "Offset zero",
			reason:     "An offset of 0 branches to PC itself ($+4)",
			offset:     0x000,
			byteOffset: 0,
		},
		{
			name:       "Small forward offset",
			reason:     "Offset 3 should branch 6 bytes past PC",
			offset:     0x003,
			byteOffset: 6,
		},
		{
			name:       "Small backward offset",
			reason:     "Offset 0x7FF is -1 in 11 bits and should branch 2 bytes before PC",
			offset:     0x7FF,
			byteOffset: -2,
		},
		{
			name:       "Forward offset with bit 7 set",
			reason:     "Offset 0x0FF is +255 in 11 bits; sign-extending from 8 bits would wrongly make it -1",
			offset:     0x0FF,
			byteOffset: 510,
		},
		{
			name:       "Forward offset above 8 bits",
			reason:     "Offset 0x100 is +256 and should branch 512 bytes past PC; masking to 8 bits would drop it",
			offset:     0x100,
			byteOffset: 512,
		},
		{
			name:       "Backward offset",
			reason:     "Offset 0x7F0 is -16 and should branch 32 bytes before PC",
			offset:     0x7F0,
			byteOffset: -32,
		},
		{
			name:       "Maximum forward offset",
			reason:     "Offset 0x3FF is +1023 and should branch 2046 bytes past PC",
			offset:     0x3FF,
			byteOffset: 2046,
		},
		{
			name:       "Maximum backward offset",
			reason:     "Offset 0x400 is -1024 and should branch 2048 bytes before PC",
			offset:     0x400,
			byteOffset: -2048,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			c.Registers.Common[pc] = instrAddr + pcLead
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[pc] = instrAddr + 4 + uint32(tt.byteOffset)

			opcode := uint16(0xE000) | tt.offset

			c.UnconditionalBranch(opcode)

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func newBLTestCPU() *CPU {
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

	return c
}

func TestLongBranchWithLinkUpper(t *testing.T) {
	const (
		lr = 14
		pc = 15

		pcLead      = uint32(4)
		instrAddr   = uint32(0x08000100)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name   string
		reason string
		nn     uint32
		wantLR uint32
	}{
		{
			name:   "Zero offset",
			reason: "LR should be PC ($+4) when the upper offset is zero",
			nn:     0x000,
			wantLR: 0x08000104,
		},
		{
			name:   "Positive offset shifted by 12",
			reason: "LR should be PC + (0x12 << 12)",
			nn:     0x012,
			wantLR: 0x08012104,
		},
		{
			name:   "Maximum positive offset",
			reason: "0x3FF is +1023, so LR should be PC + 0x3FF000",
			nn:     0x3FF,
			wantLR: 0x083FF104,
		},
		{
			name:   "Minus one is sign extended",
			reason: "0x7FF is -1 in 11 bits, so LR should be PC - 0x1000",
			nn:     0x7FF,
			wantLR: 0x07FFF104,
		},
		{
			name:   "Maximum negative offset",
			reason: "0x400 is -1024 in 11 bits, so LR should be PC - 0x400000",
			nn:     0x400,
			wantLR: 0x07C00104,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newBLTestCPU()
			c.Registers.Common[pc] = instrAddr + pcLead
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[lr] = tt.wantLR

			opcode := uint32(0xF000) | tt.nn

			c.LongBranchWithLinkUpper(uint16(opcode))

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestLongBranchWithLinkLower(t *testing.T) {
	const (
		lr = 14
		pc = 15

		pcLead      = uint32(4)
		instrAddr   = uint32(0x08000102)
		wantReturn  = uint32(0x08000105)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name     string
		reason   string
		lrBefore uint32
		nn       uint32
		wantPC   uint32
	}{
		{
			name:     "Adds lower offset shifted by 1 to LR",
			reason:   "PC should be LR + (0x11E << 1)",
			lrBefore: 0x08012104,
			nn:       0x11E,
			wantPC:   0x08012340,
		},
		{
			name:     "Zero lower offset",
			reason:   "PC should be LR when the lower offset is zero",
			lrBefore: 0x08012104,
			nn:       0x000,
			wantPC:   0x08012104,
		},
		{
			name:     "Lower offset with bit 10 set is not sign extended",
			reason:   "0x400 is +1024 halfwords here, so PC should be LR + 0x800",
			lrBefore: 0x08000104,
			nn:       0x400,
			wantPC:   0x08000904,
		},
		{
			name:     "Maximum lower offset",
			reason:   "0x7FF is +2047 halfwords here, so PC should be LR + 0xFFE",
			lrBefore: 0x08000104,
			nn:       0x7FF,
			wantPC:   0x08001102,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newBLTestCPU()
			c.Registers.Common[pc] = instrAddr + pcLead
			c.Registers.Common[lr] = tt.lrBefore
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[pc] = tt.wantPC
			wantRegisters[lr] = wantReturn

			opcode := uint32(0xF800) | tt.nn

			c.LongBranchWithLinkLower(uint16(opcode))

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, opcode, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, opcode, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestLongBranchWithLinkSequence(t *testing.T) {
	const (
		lr = 14
		pc = 15

		pcLead      = uint32(4)
		firstAddr   = uint32(0x08000100)
		wantReturn  = uint32(0x08000105)
		initialCPSR = CPSR(0x0000003F) | CPSR(thumbTestNZCV)
	)

	tests := []struct {
		name   string
		reason string
		upper  uint32
		lower  uint32
		target uint32
	}{
		{
			name:   "Forward call",
			reason: "BL at 0x08000100 with upper=0x012, lower=0x11E should call 0x08012340",
			upper:  0x012,
			lower:  0x11E,
			target: 0x08012340,
		},
		{
			name:   "Forward call with lower bit 10 set",
			reason: "BL with upper=0x000, lower=0x400 should call 0x08000904, not branch backwards",
			upper:  0x000,
			lower:  0x400,
			target: 0x08000904,
		},
		{
			name:   "Backward call",
			reason: "BL with upper=0x7FF, lower=0x77E should call 0x08000000",
			upper:  0x7FF,
			lower:  0x77E,
			target: 0x08000000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newBLTestCPU()
			c.Registers.CPSR = initialCPSR

			wantRegisters := c.Registers.Common
			wantRegisters[pc] = tt.target
			wantRegisters[lr] = wantReturn

			first := uint32(0xF000) | tt.upper
			second := uint32(0xF800) | tt.lower

			c.Registers.Common[pc] = firstAddr + pcLead
			c.LongBranchWithLinkUpper(uint16(first))

			c.Registers.Common[pc] = firstAddr + 2 + pcLead
			c.LongBranchWithLinkLower(uint16(second))

			for i, want := range wantRegisters {
				if got := c.Registers.Common[i]; got != want {
					t.Errorf(
						"Reason: %s\nRegister R%d mismatch (first=%#04x, second=%#04x)\nExpected: %#08X\nGot:      %#08X",
						tt.reason, i, first, second, want, got,
					)
				}
			}

			if c.Registers.CPSR != initialCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (first=%#04x, second=%#04x)\nExpected: %#08X\nGot:      %#08X",
					tt.reason, first, second, initialCPSR, c.Registers.CPSR,
				)
			}
		})
	}
}

func TestSoftwareInterruptAndBreakpoint(t *testing.T) {
	const (
		lr = 14
		pc = 15

		pcLead    = uint32(4)
		instrAddr = uint32(0x08000200)
	)

	tests := []struct {
		name       string
		reason     string
		nn         uint16
		cpsr       CPSR
		wantCPSR   CPSR
		wantReturn uint32
	}{
		{
			name:       "SWI from System mode",
			reason:     "SWI from System mode should enter SVC mode in ARM state with IRQs disabled and flags kept",
			nn:         0x06,
			cpsr:       CPSR(0xA000003F),
			wantCPSR:   CPSR(0xA0000093),
			wantReturn: 0x08000202,
		},
		{
			name:       "SWI from User mode",
			reason:     "SWI from User mode should enter SVC mode in ARM state with IRQs disabled and flags kept",
			nn:         0x06,
			cpsr:       CPSR(0x60000030),
			wantCPSR:   CPSR(0x60000093),
			wantReturn: 0x08000202,
		},
		{
			name:       "SWI keeps FIQ disable bit",
			reason:     "SWI should leave the F bit unchanged and set the I bit",
			nn:         0x06,
			cpsr:       CPSR(0x2000007F),
			wantCPSR:   CPSR(0x200000D3),
			wantReturn: 0x08000202,
		},
		{
			name:       "SWI with IRQs already disabled",
			reason:     "SWI should keep the I bit set when it was already set",
			nn:         0x06,
			cpsr:       CPSR(0x000000BF),
			wantCPSR:   CPSR(0x00000093),
			wantReturn: 0x08000202,
		},
		{
			name:       "SWI number zero",
			reason:     "The SWI number does not change the exception entry",
			nn:         0x00,
			cpsr:       CPSR(0xA000003F),
			wantCPSR:   CPSR(0xA0000093),
			wantReturn: 0x08000202,
		},
		{
			name:       "SWI number 0xFF",
			reason:     "The SWI number does not change the exception entry",
			nn:         0xFF,
			cpsr:       CPSR(0xA000003F),
			wantCPSR:   CPSR(0xA0000093),
			wantReturn: 0x08000202,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			c.Registers.Common[pc] = instrAddr + pcLead
			c.Registers.CPSR = tt.cpsr

			originalRegisters := c.Registers.Common

			origMode, err := c.GetCurrentMode()
			if err != nil {
				t.Fatalf("getCurrentMode failed before SWI: %v", err)
			}

			opcode := uint16(0xDF00) | tt.nn

			c.SoftwareInterruptAndBreakpoint(opcode)

			for i := 0; i <= 12; i++ {
				if got := c.Registers.Common[i]; got != originalRegisters[i] {
					t.Errorf(
						"Reason: SWI should not change R0-R12\nRegister R%d mismatch (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
						i, opcode, originalRegisters[i], got,
					)
				}
			}

			if got := c.Registers.Common[lr]; got != tt.wantReturn {
				t.Errorf(
					"Reason: %s\nLR_svc should hold the address of the next instruction (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					tt.reason, opcode, tt.wantReturn, got,
				)
			}

			if got := c.Registers.Common[pc]; got != 0x00000008 {
				t.Errorf(
					"Reason: %s\nPC should be the SWI vector (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					tt.reason, opcode, uint32(0x00000008), got,
				)
			}

			if got := c.Registers.CPSR; got != tt.wantCPSR {
				t.Errorf(
					"Reason: %s\nCPSR mismatch (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					tt.reason, opcode, uint32(tt.wantCPSR), uint32(got),
				)
			}

			if got := c.Registers.SPSR[SPSR_svc]; got != uint32(tt.cpsr) {
				t.Errorf(
					"Reason: %s\nSPSR_svc should hold the CPSR from before the SWI (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					tt.reason, opcode, uint32(tt.cpsr), got,
				)
			}

			c.BankSwitch(SVC, origMode)

			if got := c.Registers.Common[13]; got != originalRegisters[13] {
				t.Errorf(
					"Reason: Switching back from SVC should restore the original R13 (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					opcode, originalRegisters[13], got,
				)
			}

			if got := c.Registers.Common[lr]; got != originalRegisters[lr] {
				t.Errorf(
					"Reason: Switching back from SVC should restore the original R14 (opcode=%#06x)\nExpected: %#010x\nGot:      %#010x",
					opcode, originalRegisters[lr], got,
				)
			}
		})
	}

	t.Run("BKPT panics", func(t *testing.T) {
		memory := &Memory{
			EWRam: make([]byte, 256*1024),
			IWRam: make([]byte, 32*1024),
		}

		c := &CPU{
			Memory:    memory,
			Registers: &Registers{},
			Bus:       NewBus(memory),
		}
		c.Registers.Common[pc] = instrAddr + pcLead
		c.Registers.CPSR = CPSR(0x0000003F)

		defer func() {
			if recover() == nil {
				t.Errorf("Reason: BKPT is undefined on ARMv4 and should panic\nopcode=%#06x did not panic", uint16(0xBE00))
			}
		}()

		c.SoftwareInterruptAndBreakpoint(0xBE00)
	})
}
