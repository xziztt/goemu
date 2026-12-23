package cpu

import (
	"fmt"

	"goemu/logger"
)

// apply bitmask on the opcode to see if it matches the pattern for a type.
func isMatch(opcode uint32, mask uint32, value uint32) bool {
	return (opcode & mask) == value
}

func isBranchInstruction(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1110_0000_0000_0000_0000_0000_0000, 0b0000_1010_0000_0000_0000_0000_0000_0000)
}

func isBranchAndExchangeInstruction(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1111_1111_1111_1111_1111_1111_0000, 0b0000_0001_0010_1111_1111_1111_0001_0000)
}

func isMultiply(opcode uint32) bool {
	// ideally we can check for 27-25, 7-5 and bit 23 (MUL/MLA vs Extended MUL)
	// In order to check if the opcode is mul related, we can use a single mask here
	return isMatch(opcode, 0b0000_1110_0000_0000_0000_0000_1111_0000, 0b0000_0000_0000_0000_0000_0000_1001_0000)
}

// Checking for bits 27-26 only
func isSingleDataTransfer(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1100_0000_0000_0000_0000_0000_0000, 0b0000_0100_0000_0000_0000_0000_0000_0000)
}

func isPSRTransfer(opcode uint32) bool {
	isMRS := isMatch(opcode,
		0b0000_1111_1011_1111_0000_1111_1111_1111,
		0b0000_0001_0000_1111_0000_0000_0000_0000,
	)

	isMSRReg := isMatch(opcode,
		0b0000_1111_1011_0000_1111_1111_1111_0000,
		0b0000_0001_0010_0000_1111_0000_0000_0000,
	)

	isMSRImm := isMatch(opcode,
		0b0000_1111_1011_0000_1111_0000_0000_0000,
		0b0000_0011_0010_0000_1111_0000_0000_0000,
	)

	return isMRS || isMSRReg || isMSRImm
}

func isHalfWord(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1110_0000_0000_0000_0000_1001_0000, 0b0000_00000_0000_0000_0000_0000_1001_0000)
}

func isBlockDataTransfer(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1110_0000_0000_0000_0000_00000_0000, 0b0000_1000_0000_0000_0000_0000_0000_0000)
}

func isSingleDataSwap(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1111_1011_0000_0000_1111_1111_0000, 0b0000_0001_0000_0000_0000_0000_1001_0000)
}

func isDataProcessing(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1100_0000_0000_0000_0000_0000_0000, 0b0000_0000_0000_0000_0000_0000_0000_0000)
}

func isSoftwareInterrupt(opcode uint32) bool {
	return isMatch(opcode, 0b0000_1111_0000_0000_0000_0000_0000_0000, 0b0000_1111_0000_0000_0000_0000_0000_0000)
}

func (c *CPU) DecodeArm32(op uint32) {
	log := logger.New()
	c.Registers.Common[PC] += 8
	switch {
	case isBranchAndExchangeInstruction(op):
		log.Debug("isBranchAndExchangeInstruction returned true")
		c.BranchExchange(op)
	case isBranchInstruction(op):
		c.Branch(op)
	case isSingleDataSwap(op):
		c.SingleDataSwap(op)
	case isMultiply(op):
		c.Multiply(op)
	case isHalfWord(op):
		c.HalfWord(op)
	case isBlockDataTransfer(op):
		c.Block(op)
	case isSingleDataTransfer(op):
		c.SingleDataTransfer(op)
	case isPSRTransfer(op):
		log.Debug("PSRTransfer returned true")
		c.PSRTransfer(op)
	case isDataProcessing(op):
		log.Debug("Data Processing returned true")
		c.DataProcessing(op)
	case isSoftwareInterrupt(op):
		c.SoftwareInterrupt(op)
	default:
		panic(fmt.Sprintf("invalid opcode at %08X, value: %08X", c.Registers.Common[PC], op))
	}
}
