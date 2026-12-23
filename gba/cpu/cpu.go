package cpu

import (
	"errors"

	"goemu/gba/ppu"
)

type CPU struct {
	Memory    *Memory
	Registers *Registers
	Bus       *Bus
	PPU       *ppu.PPU
	Cycles    uint32
}

type CPUModes uint32

const (
	User   CPUModes = 0x10 // Normal application level mode
	System          = 0x1F // Privileged application level mode
	FIQ             = 0x11 // Fast interrupt request mode, handles important and time-critical interrupts
	SVC             = 0x13 // Supervisor mode, handles syscalls if required
	ABT             = 0x17 // Memory access exception mode
	IRQ             = 0x12 // Interrupt request mode
	UND             = 0x1B // Undefined instruction mode
	UNK             = 0x0
)

func ToCPUModeType(mode uint32) (CPUModes, error) {
	switch mode {
	case 0x10:
		return User, nil
	case 0x1F:
		return System, nil
	case 0x11:
		return FIQ, nil
	case 0x12:
		return IRQ, nil
	case 0x13:
		return SVC, nil
	case 0x17:
		return ABT, nil
	case 0x1B:
		return UND, nil
	}
	return 0, errors.New("unknown CPU mode")
}

func (c *CPU) New() CPU {
	memory := NewMemory()
	ppu := ppu.NewPPU()
	return CPU{
		Memory:    memory,
		Registers: NewRegisters(),
		Bus:       NewBus(memory, ppu),
		PPU:       ppu,
	}
}

// This function should be called when an operation that could possibly switch mode to THUMB occurs
func (c *CPU) switchModes() {
	if setThumb := c.Registers.Common[PC] & 0x1; setThumb == 1 {
		c.Registers.CPSR = (c.Registers.CPSR&^(1<<THUMB_CPSR) | (1 << THUMB_CPSR))

		// Set the 0th bit to 0, PC already contains the value of Rn by this point
		// &^1 creates 1111.....0
		c.Registers.Common[PC] &^= 1
	}

	// Go back to ARM Mode
	// clearn bits 0 and 1 since ARM instruction starting addresses need to be word aligned (divisible by 4)
	c.Registers.Common[PC] &^= 3
}

// Placeholder function to skip cycles
func (c *CPU) skip(cycles uint32) {
}

func (c *CPU) GetCurrentMode() (CPUModes, error) {
	return ToCPUModeType(uint32(c.Registers.CPSR) & 0x1F)
}

func (c *CPU) BankSwitch(oldMode CPUModes, newMode CPUModes) {
	// store the existing mode's registers into it's bank register
	switch oldMode {
	case User, System:
		c.Registers.UserSystemBank = UserSystemBankRegisters([]uint32{c.Registers.Common[13], c.Registers.Common[14]})
	case FIQ:
		// store current values of 8-14 into FIQ
		toBank := append([]uint32{}, c.Registers.Common[8:15]...)
		c.Registers.FIQ = FIQRegisters(toBank)
		copy(c.Registers.Common[8:13], c.Registers.NormalRegistersForFIQ[:])
	case IRQ:
		c.Registers.IRQ = IRQRegisters([]uint32{c.Registers.Common[13], c.Registers.Common[14]})
	case SVC:
		c.Registers.SVC = SVCRegisters([]uint32{c.Registers.Common[13], c.Registers.Common[14]})
	case ABT:
		c.Registers.ABT = ABTRegisters([]uint32{c.Registers.Common[13], c.Registers.Common[14]})
	case UND:
		c.Registers.UND = UNDRegisters([]uint32{c.Registers.Common[13], c.Registers.Common[14]})
	}

	switch newMode {
	case User, System:
		c.Registers.Common[SP] = c.Registers.UserSystemBank[0]
		c.Registers.Common[LR] = c.Registers.UserSystemBank[1]
	case FIQ:
		copy(c.Registers.NormalRegistersForFIQ[:], c.Registers.Common[8:13])
		copy(c.Registers.Common[8:15], c.Registers.FIQ[:])

	case IRQ:
		c.Registers.Common[SP] = c.Registers.IRQ[0]
		c.Registers.Common[LR] = c.Registers.IRQ[1]
	case SVC:
		c.Registers.Common[SP] = c.Registers.SVC[0]
		c.Registers.Common[LR] = c.Registers.SVC[1]
	case ABT:
		c.Registers.Common[SP] = c.Registers.ABT[0]
		c.Registers.Common[LR] = c.Registers.ABT[1]
	case UND:
		c.Registers.Common[SP] = c.Registers.UND[0]
		c.Registers.Common[LR] = c.Registers.UND[1]
	}
}

func (c *CPU) GetCurrentCPUMode() States {
	switch c.Registers.GetCPSRBit(THUMB_CPSR) {
	case 1:
		return THUMB
	case 0:
		return ARM
	// this would never happen
	default:
		panic("Invalid CPU State")
	}
}
