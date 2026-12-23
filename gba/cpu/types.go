// Types to be used to represent a ARM7TDMI CPU.
package cpu

import "fmt"

type States int

const (
	ARM States = iota
	THUMB
)

func (s States) String() string {
	switch s {
	case ARM:
		return "ARM"
	case THUMB:
		return "THUMB"
	default:
		return fmt.Sprintf("States(%d)", s)
	}
}

type ShiftType uint32

const (
	LSL ShiftType = iota
	LSR
	ASR
	ROR
)

type Registers struct {
	Common                CommonRegisters
	FIQ                   FIQRegisters
	SVC                   SVCRegisters
	ABT                   ABTRegisters
	IRQ                   IRQRegisters
	UND                   UNDRegisters
	UserSystemBank        UserSystemBankRegisters
	CPSR                  CPSR
	SPSR                  SPSR
	NormalRegistersForFIQ NormalRegistersForFIQ
}

var registers *Registers

func NewRegisters() *Registers {
	if registers == nil {
		registers = &Registers{}
	}
	return registers
}

const (
	PC = 15
	LR = 14
	SP = 13
)

type (
	CommonRegisters         [16]uint32
	FIQRegisters            [7]uint32
	SVCRegisters            [2]uint32
	ABTRegisters            [2]uint32
	IRQRegisters            [2]uint32
	UNDRegisters            [2]uint32
	CPSR                    uint32
	SPSR                    [5]uint32
	UserSystemBankRegisters [2]uint32
	// stores banked 8-12 registers when mode switches to/from FIQ
	NormalRegistersForFIQ [5]uint32
)

const (
	SPSR_fiq = iota
	SPSR_svc
	SPSR_abt
	SPSR_irq
	SPSR_und
)

type CPSRIndex uint32

const (
	Mode       CPSRIndex = 0
	THUMB_CPSR CPSRIndex = 5
	FIQ_CPSR   CPSRIndex = 6
	IRQ_CPSR   CPSRIndex = 7
	V          CPSRIndex = 28
	C          CPSRIndex = 29
	Z          CPSRIndex = 30
	N          CPSRIndex = 31
)

func (r *Registers) GetSPSRLoc(mode CPUModes) uint32 {
	switch mode {
	// since User and CPU does not have banked registers, return current CPSR
	case User, System:
		return uint32(r.CPSR)
	case FIQ:
		return SPSR_fiq
	case SVC:
		return SPSR_svc
	case ABT:
		return SPSR_abt
	case IRQ:
		return SPSR_irq
	case UND:
		return SPSR_und
	}
	panic("unedfined")
}

func (r *Registers) SetCPSRBit(index CPSRIndex, val uint32) {
	if index == Mode {
		r.CPSR = CPSR((uint32(r.CPSR) &^ 0x1F) | (val & 0x1F))
	} else {
		if val == 1 {
			r.CPSR |= (1 << index)
		} else {
			r.CPSR &^= (1 << index)
		}
	}
}

func (r *Registers) GetCPSRBit(index CPSRIndex) uint32 {
	return (uint32(r.CPSR) >> index) & 0x1
}
