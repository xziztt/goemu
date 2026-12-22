package ppu

import (
	"goemu/logger"
)

// VCOUNT is a 16 bit location that can have values from 0-227
// GBA has a resolution of 240x160, 0-159 values for VCOUNT denotes the individual horizontal rows
// 160-227 values are used for timing, they do not draw anything on the screen.
type PPU struct {
	DISPCNT  uint16
	GREENSWP uint16
	DISPSTAT uint16
	VCOUNT   uint16
	Cycle    uint32
}

func NewPPU() *PPU {
	return &PPU{}
}

const (
	HdrawCycles     = 960
	MaxCyclePerLine = 1232
	MaxLines        = 228
	MaxVDrawCount   = 160
)

type PPULocation uint32

const (
	DISPCNTAddr  PPULocation = 0x04000000
	VCOUNTAddr   PPULocation = 0x04000006
	DISPSTATAddr PPULocation = 0x04000004
)

type DISPSTAT uint32

const (
	VBlank DISPSTAT = iota
	HBlank
	VCounterMatch
	VBlankIRQEnable
	HBlankIRQEnable
	VCounterIRQEnable
	VCountSetting = 8 // also called LYC 8-15 bits of DISPSTAT
)

func (p *PPU) SetDISPSTAT(loc DISPSTAT, val uint16) {
	if loc == VCountSetting {
		// clear out 8 bits
		p.DISPSTAT &^= (0xFF << 8)
		p.DISPSTAT |= (val & 0xFF) << 8
		return
	}
	if val == 1 {
		p.DISPSTAT |= (1 << loc)
	} else {
		p.DISPSTAT &^= (1 << loc)
	}
}

func (p *PPU) WritePPU(loc PPULocation, val uint16) {
	switch loc {
	case DISPCNTAddr:
		p.DISPCNT = val
	case VCOUNTAddr:
		p.VCOUNT = val
	case DISPSTATAddr:
		p.DISPSTAT = val
	}
}

func (p *PPU) ReadPPU(loc uint32) uint8 {
	switch loc {
	case 0x04000000:
		return uint8(p.DISPCNT & 0xFF)
	case 0x04000001:
		return uint8(p.DISPCNT >> 8)
	case 0x04000004:
		return uint8(p.DISPSTAT & 0xFF)
	case 0x04000005:
		return uint8(p.DISPSTAT >> 8)
	case 0x04000006:
		return uint8(p.VCOUNT & 0xFF)
	case 0x04000007:
		return uint8(p.VCOUNT >> 8)
	default:
		panic("invalid ppu address")
	}
}

// HBLANK -> 272 cycle pause that happens after each line is drawn
// VBLANK -> after 0-159 visible lines are complete, the invisible draw that happens from 160-227
func (p *PPU) Step(currCycle uint32) {
	logger := logger.New()
	p.Cycle += currCycle

	// if line is done, reset cycle count
	// assume that curr cycle count is at 1234, that is 2 more than MaxCyclePerLine
	// the remaining 2 cycles go into drawing the next line so that ppu cycles sync with cpu cycles
	// >= MaxCyclesPerLine because that is when we start updating DISPSTAT
	for p.Cycle >= MaxCyclePerLine {
		// logger.Debug("line not done")
		p.Cycle -= MaxCyclePerLine
		p.SetDISPSTAT(HBlank, 0)

		// increment VCOUNT as we move to the next line
		p.VCOUNT += 1
		if p.VCOUNT >= MaxLines {
			p.VCOUNT = 0
		}

		if p.VCOUNT >= MaxVDrawCount {
			// set VBLANK flags
			p.SetDISPSTAT(VBlank, 1)
		} else if p.VCOUNT == MaxLines-1 { // set VBLANK to 0 at according to GBATEK at 227, not 228
			p.SetDISPSTAT(VBlank, 0)
		}
	}

	// once hdraw is done, check if the cycle is in HBlank and update the flags in DISPSTAT
	if p.Cycle > HdrawCycles {
		p.SetDISPSTAT(HBlank, 1)
	}

	if p.VCOUNT == (p.DISPSTAT>>8)&0xFF {
		p.SetDISPSTAT(VCounterMatch, 1)
	} else {
		p.SetDISPSTAT(VCounterMatch, 0)
	}

	logger.Debug("After step: %x,", "DISPSTAT:", p.DISPSTAT, "Cycle:", currCycle)
}
