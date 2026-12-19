package ppu

// VCOUNT is a 16 bit location that can have values from 0-227
// GBA has a resolution of 240x160, 0-159 values for VCOUNT denotes the individual horizontal rows
// 160-227 values are used for timing, they do not draw anything on the screen.
type PPU struct {
	DISPCNT  uint16
	GREENSWP uint16
	DISPSTAT uint16
	VCOUNT   uint16
}

func NewPPU() *PPU {
	return &PPU{}
}

type PPULocation uint32

const (
	VCOUNTAddr   PPULocation = 0x04000006
	DISPSTATAddr PPULocation = 0x04000004
)

func (p *PPU) WritePPU(loc PPULocation, val uint16) {
	switch loc {
	case VCOUNTAddr:
		p.DISPCNT = val
	case DISPSTATAddr:
		p.DISPSTAT = val
	}
}
