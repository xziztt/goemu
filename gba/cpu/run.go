package cpu

import (
	"fmt"
	"os"

	"goemu/logger"
)

// SetupWithoutBios sets the state to the point which BIOS leaves them in
func (c *CPU) SetupWithoutBios() {
	// Setup registers with the final values that BIOS sets it to
	for i := range c.Registers.Common {
		c.Registers.Common[i] = 0
	}
	c.Registers.CPSR = CPSR(0x1F)
	c.Registers.Common[SP] = 0x3007F00
	c.Registers.SVC = SVCRegisters([]uint32{0x3007FE0, 0})
	c.Registers.IRQ = IRQRegisters([]uint32{0x3007FA0, 0})
	c.Registers.Common[PC] = 0x08000000
}

func (c *CPU) LoadRom(rp string) {
	file, err := os.ReadFile(rp)
	if err != nil {
		panic("error loading the rom")
	}
	copy(c.Bus.memory.GamePakROMRegion[:], file)
}

func (c *CPU) Step() int {
	log := logger.New()
	// for now hardcoding cycles for each instr as 3
	// TODO: make each instruction type return appropriate timings
	// TODO: Handle interrupts here based on IRQ
	cycles := 3
	mode := c.GetCurrentCPUMode()
	pc := c.Registers.Common[PC]
	log.Debug("CPU.Step()", "cpu mode", mode.String(), "addr", fmt.Sprintf("%x", pc))
	switch mode {
	case THUMB:
		op := c.Bus.Read16(pc)
		log.Debug("THUMB instruction opcode", "opcode", fmt.Sprintf("%x", op))
		c.DecodeThumb(op)
	case ARM:
		opcode := c.Bus.Read32(pc)
		if c.CheckCondition(opcode >> 28) {
			log.Debug("ARM instruction opcode", "opcode", fmt.Sprintf("%x", opcode))
			c.DecodeArm32(opcode)
		} else {
			log.Debug("ARM Condition false for opcode", "opcode", fmt.Sprintf("%x", opcode))
			// instr skipped
			cycles = 1
		}
	}

	// if pc not changed by the instruction, update PC
	// for THUMB, update by 2 bytes
	// for ARM, 4 bytes
	if c.Registers.Common[PC] == pc+8 {
		if c.GetCurrentCPUMode() == THUMB {
			c.Registers.Common[PC] = pc + 2
		} else {
			c.Registers.Common[PC] = pc + 4
		}
	}
	return cycles
}

func (c *CPU) CheckCondition(cond uint32) bool {
	switch cond {
	case 0x0:
		return c.Registers.GetCPSRBit(Z) == 1
	case 0x1:
		return c.Registers.GetCPSRBit(Z) == 0
	case 0x2:
		return c.Registers.GetCPSRBit(C) == 1
	case 0x3:
		return c.Registers.GetCPSRBit(C) == 0
	case 0x4:
		return c.Registers.GetCPSRBit(N) == 1
	case 0x5:
		return c.Registers.GetCPSRBit(N) == 0
	case 0x6:
		return c.Registers.GetCPSRBit(V) == 1
	case 0x7:
		return c.Registers.GetCPSRBit(V) == 0
	case 0x8:
		return c.Registers.GetCPSRBit(C) == 1 && c.Registers.GetCPSRBit(Z) == 0
	case 0x9:
		return c.Registers.GetCPSRBit(C) == 0 && c.Registers.GetCPSRBit(Z) == 1
	case 0xA:
		return c.Registers.GetCPSRBit(N) == c.Registers.GetCPSRBit(V)
	case 0xB:
		return c.Registers.GetCPSRBit(N) != c.Registers.GetCPSRBit(V)
	case 0xC:
		return c.Registers.GetCPSRBit(Z) == 0 && (c.Registers.GetCPSRBit(N) == c.Registers.GetCPSRBit(V))
	case 0xD:
		return c.Registers.GetCPSRBit(Z) == 1 || (c.Registers.GetCPSRBit(N) != c.Registers.GetCPSRBit(V))
	case 0xE:
		return true
	default:
		return false
	}
}
