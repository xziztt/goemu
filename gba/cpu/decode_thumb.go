package cpu

func isValidMask(mask, opcode, res uint16) bool {
	return (mask & opcode) == res
}

func isMoveShiftedRegister(opcode uint16) bool {
	return isValidMask(0b1110000000000000, opcode, 0b0000000000000000) && !isAddOrSub(opcode)
}

func isAddOrSub(opcode uint16) bool {
	return isValidMask(0b1111100000000000, opcode, 0b0001100000000000)
}

func isMCAS(opcode uint16) bool {
	return isValidMask(0b1110000000000000, opcode, 0b0010000000000000)
}

func isALU(opcode uint16) bool {
	return isValidMask(0b1111110000000000, opcode, 0b0100000000000000)
}

func isHiRegisterOps(opcode uint16) bool {
	return isValidMask(0b1111110000000000, opcode, 0b0100010000000000)
}

func isLoadPCRelative(opcode uint16) bool {
	return isValidMask(0b1111100000000000, opcode, 0b0100100000000000)
}

func isLoadStoreWithRegister(opcode uint16) bool {
	return isValidMask(0b1111001000000000, opcode, 0b0101000000000000)
}

func isLoadStoreSignExtended(opcode uint16) bool {
	return isValidMask(0b1111001000000000, opcode, 0b0101001000000000)
}

func isLoadStoreWithImmOffset(opcode uint16) bool {
	return isValidMask(0b1110000000000000, opcode, 0b0110000000000000)
}

func isLoadStoreHalfWord(opcode uint16) bool {
	return isValidMask(0b1111000000000000, opcode, 0b1000000000000000)
}

func isLoadStoreSPRelative(opcode uint16) bool {
	return isValidMask(0b1111000000000000, opcode, 0b1001000000000000)
}

func isGetRelativeAddress(opcode uint16) bool {
	return isValidMask(0b1111000000000000, opcode, 0b1010000000000000)
}

func isAddOffsetToSp(opcode uint16) bool {
	return isValidMask(0b1111111100000000, opcode, 0b1011000000000000)
}

func isPushPop(opcode uint16) bool {
	return isValidMask(0b1111011000000000, opcode, 0b1011010000000000)
}

func isMultipleLoadStore(opcode uint16) bool {
	return isValidMask(0b1111000000000000, opcode, 0b1100000000000000)
}

// the mask also matches SWI, hence make sure that 8th bit is <E, E is undefined and F is reserved for SWI
func isConditionalBranch(opcode uint16) bool {
	return isValidMask(0b1111000000000000, opcode, 0b1101000000000000) && (opcode>>8)&0xF < 0xE
}

func isUnconditionalBranch(opcode uint16) bool {
	return isValidMask(0b1111100000000000, opcode, 0b1110000000000000)
}

func isLongBranchWithLinkUpper(opcode uint16) bool {
	return isValidMask(0b1111100000000000, opcode, 0b1111000000000000)
}

func isLongBranchWithLinkLower(opcode uint16) bool {
	return isValidMask(0b1111100000000000, opcode, 0b1111100000000000)
}

func isSoftwareIntrrOrBreakpoint(opcode uint16) bool {
	return isValidMask(0b1111111100000000, opcode, 0b1101111100000000) || isValidMask(0b1111111100000000, opcode, 0b1011111000000000)
}

// DecodeThumb decodes a THUMB opcode, executes it and returns the cycles required to execute it
// For now, return an approximate cycle count, return 1 each for n, b and m
// n = number of words transferred
// b = number of cycles spent in coprocessor busy-wait loop
// m = depends on most significant byte(s) of multiplier operand
func (c *CPU) DecodeThumb(opcode uint16) {
	c.Registers.Common[PC] += 4
	switch {
	case isMoveShiftedRegister(opcode):
		c.MoveShiftedRegister(opcode)
	case isAddOrSub(opcode):
		c.AddSub(opcode)
	case isMCAS(opcode):
		c.MovCmpAddSubImm(opcode)
	case isALU(opcode):
		c.ALUOperations(opcode)
	case isHiRegisterOps(opcode):
		c.HiRegisterOperations(opcode)
	case isLoadPCRelative(opcode):
		c.LoadPCRelative(opcode)
	case isLoadStoreWithRegister(opcode):
		c.LoadStoreWithRegisterOffset(opcode)
	case isLoadStoreSignExtended(opcode):
		c.LoadStoreSignExtended(opcode)
	case isLoadStoreWithImmOffset(opcode):
		c.LoadStoreWithImmOffset(opcode)
	case isLoadStoreHalfWord(opcode):
		c.LoadStoreHalfWord(opcode)
	case isLoadStoreSPRelative(opcode):
		c.LoadStoreSPRelative(opcode)
	case isGetRelativeAddress(opcode):
		c.GetRelativeAddress(opcode)
	case isAddOffsetToSp(opcode):
		c.AddOffsetToStackPointer(opcode)
	case isPushPop(opcode):
		c.PushPopRegisters(opcode)
	case isMultipleLoadStore(opcode):
		c.MultipleLoadStore(opcode)
	case isConditionalBranch(opcode):
		c.ConditionalBranch(opcode)
	case isUnconditionalBranch(opcode):
		c.UnconditionalBranch(opcode)
	case isLongBranchWithLinkLower(opcode):
		c.LongBranchWithLinkLower(opcode)
	case isLongBranchWithLinkUpper(opcode):
		c.LongBranchWithLinkUpper(opcode)
	case isSoftwareIntrrOrBreakpoint(opcode):
		c.SoftwareInterruptAndBreakpoint(opcode)
	}
	c.Registers.Common[PC] += 4
}
