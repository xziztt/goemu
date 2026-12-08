package cpu

import "testing"

func TestIsValidMask(t *testing.T) {
	tests := []struct {
		name   string
		mask   uint16
		opcode uint16
		res    uint16
		want   bool
	}{
		{"Matching bits under mask", 0xF000, 0x5ABC, 0x5000, true},
		{"Bits outside mask are ignored", 0xF000, 0x5FFF, 0x5000, true},
		{"Mismatching bits under mask", 0xF000, 0x6000, 0x5000, false},
		{"Zero mask always matches zero result", 0x0000, 0xFFFF, 0x0000, true},
		{"Full mask needs exact match", 0xFFFF, 0xDF06, 0xDF06, true},
		{"Full mask rejects one-bit difference", 0xFFFF, 0xDF07, 0xDF06, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidMask(tt.mask, tt.opcode, tt.res); got != tt.want {
				t.Errorf(
					"isValidMask(%#06x, %#06x, %#06x)\nExpected: %v\nGot:      %v",
					tt.mask, tt.opcode, tt.res, tt.want, got,
				)
			}
		})
	}
}

func TestThumbFormatPredicates(t *testing.T) {
	predicates := []struct {
		name string
		fn   func(uint16) bool
	}{
		{"THUMB.1 isMoveShiftedRegister", isMoveShiftedRegister},
		{"THUMB.2 isAddOrSub", isAddOrSub},
		{"THUMB.3 isMCAS", isMCAS},
		{"THUMB.4 isALU", isALU},
		{"THUMB.5 isHiRegisterOps", isHiRegisterOps},
		{"THUMB.6 isMemoryLoadStore", isMemoryLoadStore},
		{"THUMB.7 isLoadStoreWithRegister", isLoadStoreWithRegister},
		{"THUMB.8 isLoadStoreSignExtended", isLoadStoreSignExtended},
		{"THUMB.9 isLoadStoreWithImmOffset", isLoadStoreWithImmOffset},
		{"THUMB.10 isLoadStoreHalfWord", isLoadStoreHalfWord},
		{"THUMB.11 isLoadStoreSPRelative", isLoadStoreSPRelative},
		{"THUMB.12 isGetRelativeAddress", isGetRelativeAddress},
		{"THUMB.13 isAddOffsetToSp", isAddOffsetToSp},
		{"THUMB.14 isPushPop", isPushPop},
		{"THUMB.15 isMultipleLoadStore", isMultipleLoadStore},
		{"THUMB.16 isConditionalBranch", isConditionalBranch},
		{"THUMB.17 isSoftwareIntrrOrBreakpoint", isSoftwareIntrrOrBreakpoint},
		{"THUMB.18 isUnconditionalBranch", isUnconditionalBranch},
	}

	tests := []struct {
		name   string
		opcode uint16
		want   string
	}{
		{"LSL R0,R0,#0", 0x0000, "THUMB.1 isMoveShiftedRegister"},
		{"LSR R3,R0,#1", 0x0843, "THUMB.1 isMoveShiftedRegister"},
		{"ASR R0,R0,#0", 0x1000, "THUMB.1 isMoveShiftedRegister"},
		{"ASR with all operand bits set", 0x17FF, "THUMB.1 isMoveShiftedRegister"},

		{"ADD R0,R0,R0", 0x1800, "THUMB.2 isAddOrSub"},
		{"ADD R0,R0,#0", 0x1C00, "THUMB.2 isAddOrSub"},
		{"SUB R7,R7,#0", 0x1E3F, "THUMB.2 isAddOrSub"},
		{"SUB with all operand bits set", 0x1FFF, "THUMB.2 isAddOrSub"},

		{"MOV R0,#0", 0x2000, "THUMB.3 isMCAS"},
		{"CMP R7,#255", 0x2FFF, "THUMB.3 isMCAS"},
		{"SUB R7,#255", 0x3FFF, "THUMB.3 isMCAS"},

		{"AND R0,R0", 0x4000, "THUMB.4 isALU"},
		{"MVN R7,R7", 0x43FF, "THUMB.4 isALU"},

		{"ADD R0,R0 hi form", 0x4400, "THUMB.5 isHiRegisterOps"},
		{"BX LR", 0x4770, "THUMB.5 isHiRegisterOps"},
		{"Hi register op with all operand bits set", 0x47FF, "THUMB.5 isHiRegisterOps"},

		{"LDR R0,[PC,#0]", 0x4800, "THUMB.6 isMemoryLoadStore"},
		{"LDR R7,[PC,#1020]", 0x4FFF, "THUMB.6 isMemoryLoadStore"},

		{"STR R0,[R0,R0]", 0x5000, "THUMB.7 isLoadStoreWithRegister"},
		{"LDRB R0,[R0,R0]", 0x5C00, "THUMB.7 isLoadStoreWithRegister"},
		{"LDRB with all operand bits set", 0x5DFF, "THUMB.7 isLoadStoreWithRegister"},

		{"STRH R0,[R0,R0]", 0x5200, "THUMB.8 isLoadStoreSignExtended"},
		{"LDSH R0,[R0,R0]", 0x5E00, "THUMB.8 isLoadStoreSignExtended"},
		{"LDSH with all operand bits set", 0x5FFF, "THUMB.8 isLoadStoreSignExtended"},

		{"STR R0,[R0,#0]", 0x6000, "THUMB.9 isLoadStoreWithImmOffset"},
		{"LDR R0,[R0,#0]", 0x6800, "THUMB.9 isLoadStoreWithImmOffset"},
		{"LDRB R7,[R7,#31]", 0x7FFF, "THUMB.9 isLoadStoreWithImmOffset"},

		{"STRH R0,[R0,#0]", 0x8000, "THUMB.10 isLoadStoreHalfWord"},
		{"LDRH R7,[R7,#62]", 0x8FFF, "THUMB.10 isLoadStoreHalfWord"},

		{"STR R0,[SP,#0]", 0x9000, "THUMB.11 isLoadStoreSPRelative"},
		{"LDR R7,[SP,#1020]", 0x9FFF, "THUMB.11 isLoadStoreSPRelative"},

		{"ADD R0,PC,#0", 0xA000, "THUMB.12 isGetRelativeAddress"},
		{"ADD R7,SP,#1020", 0xAFFF, "THUMB.12 isGetRelativeAddress"},

		{"ADD SP,#0", 0xB000, "THUMB.13 isAddOffsetToSp"},
		{"ADD SP,#-508", 0xB0FF, "THUMB.13 isAddOffsetToSp"},

		{"PUSH {}", 0xB400, "THUMB.14 isPushPop"},
		{"PUSH {R0-R7,LR}", 0xB5FF, "THUMB.14 isPushPop"},
		{"POP {}", 0xBC00, "THUMB.14 isPushPop"},
		{"POP {R0-R7,PC}", 0xBDFF, "THUMB.14 isPushPop"},

		{"STMIA R0!,{}", 0xC000, "THUMB.15 isMultipleLoadStore"},
		{"LDMIA R7!,{R0-R7}", 0xCFFF, "THUMB.15 isMultipleLoadStore"},

		{"BEQ +0", 0xD000, "THUMB.16 isConditionalBranch"},
		{"BEQ -2", 0xD0FF, "THUMB.16 isConditionalBranch"},
		{"BLE -2", 0xDDFF, "THUMB.16 isConditionalBranch"},

		{"SWI 0", 0xDF00, "THUMB.17 isSoftwareIntrrOrBreakpoint"},
		{"SWI 255", 0xDFFF, "THUMB.17 isSoftwareIntrrOrBreakpoint"},
		{"BKPT 0", 0xBE00, "THUMB.17 isSoftwareIntrrOrBreakpoint"},
		{"BKPT 255", 0xBEFF, "THUMB.17 isSoftwareIntrrOrBreakpoint"},

		{"B +0", 0xE000, "THUMB.18 isUnconditionalBranch"},
		{"B -2", 0xE7FF, "THUMB.18 isUnconditionalBranch"},

		{"BL first half", 0xF000, ""},
		{"BL first half with all offset bits set", 0xF7FF, ""},
		{"BL second half", 0xF800, ""},
		{"BL second half with all offset bits set", 0xFFFF, ""},

		{"Undefined conditional branch with condition E", 0xDE00, ""},
		{"Undefined conditional branch with condition E and offset", 0xDEFF, ""},
		{"Undefined BLX suffix (ARMv5 only)", 0xE800, ""},
		{"Undefined 1011 0001 pattern", 0xB100, ""},
		{"Undefined 1011 0010 pattern", 0xB200, ""},
		{"Undefined 1011 0110 pattern", 0xB600, ""},
		{"Undefined 1011 1010 pattern", 0xBA00, ""},
		{"Undefined 1011 1111 pattern", 0xBF00, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, p := range predicates {
				want := p.name == tt.want
				if got := p.fn(tt.opcode); got != want {
					if want {
						t.Errorf(
							"opcode=%#06x (%s)\n%s should match but did not",
							tt.opcode, tt.name, p.name,
						)
					} else {
						t.Errorf(
							"opcode=%#06x (%s)\n%s should not match but did",
							tt.opcode, tt.name, p.name,
						)
					}
				}
			}
		})
	}
}
