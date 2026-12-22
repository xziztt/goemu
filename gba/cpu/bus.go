package cpu

import (
	"fmt"
	"slices"

	"goemu/gba/ppu"
)

type Bus struct {
	memory *Memory
	ppu    *ppu.PPU
}

func NewBus(memory *Memory, ppu *ppu.PPU) *Bus {
	bus := &Bus{
		memory: memory,
		ppu:    ppu,
	}
	return bus
}

func GetMemoryRegion(m uint32) (MemoryRegions, error) {
	switch {
	case m >= 0x00 && m < 0x02:
		return BiosRegion, nil
	case m >= 0x02 && m < 0x03:
		return EWRAMRegion, nil
	case m >= 0x03 && m < 0x04:
		return IWRAMRegion, nil
	case m >= 0x04 && m < 0x05:
		return IORegion, nil
	case m >= 0x05 && m < 0x06:
		return PaletteRAMRegion, nil
	case m >= 0x06 && m < 0x07:
		return VRAMRegion, nil
	case m >= 0x07 && m < 0x08:
		return OAMRegion, nil
	case m >= 0x08 && m < 0x0E:
		return GamePakROMRegion, nil
	default:
		return 0, fmt.Errorf("invalid memory region") // Invalid region
	}
}

// Each memory region has different access times, calculate cycle count based on region and size
func CalculateCycleCount(memoryRegion MemoryRegions, size int) (int, error) {
	switch memoryRegion {
	case BiosRegion:
		return 1, nil
	case EWRAMRegion:
		return 1, nil
	case IWRAMRegion:
		if slices.Contains([]int{8, 16}, size) {
			return 3, nil
		} else {
			return 6, nil
		}
	case IORegion:
		return 1, nil
	case OAMRegion:
		return 1, nil
	case PaletteRAMRegion:
		if slices.Contains([]int{8, 16}, size) {
			return 1, nil
		} else {
			return 2, nil
		}
	case VRAMRegion:
		if slices.Contains([]int{8, 16}, size) {
			return 1, nil
		} else {
			return 2, nil
		}
	case GamePakROMRegion:
		if slices.Contains([]int{8, 16}, size) {
			return 5, nil
		} else {
			return 8, nil
		}
	case GamePakSaveRegion:
		return 5, nil
	}
	return 0, nil // Invalid region
}

//	 Read8 reads a single byte from addr using appropriate Region specific rules
//	 00000000-00003FFF   BIOS - System ROM         (16 KBytes)
//		00004000-01FFFFFF   Not used
//		02000000-0203FFFF   WRAM - On-board Work RAM  (256 KBytes) 2 Wait
//		02040000-02FFFFFF   Not used
//		03000000-03007FFF   WRAM - On-chip Work RAM   (32 KBytes)
//		03008000-03FFFFFF   Not used
//		04000000-040003FE   I/O Registers
//		04000400-04FFFFFF   Not used
//
// 05000000-050003FF   BG/OBJ Palette RAM       (1 KB)
// 05000400-05FFFFFF   Not used (mirrored)
// 06000000-06017FFF   VRAM - Video RAM         (96 KB)
// 06018000-06FFFFFF   Not used (partially mirrored)
//
// 07000000-070003FF   OAM - OBJ Attributes     (1 KB)
// 07000400-07FFFFFF   Not used (mirrored)
//
// 08000000-09FFFFFF   Game Pak ROM - Wait State 0
// 0A000000-0BFFFFFF   Game Pak ROM - Wait State 1
// 0C000000-0DFFFFFF   Game Pak ROM - Wait State 2
//
// 0E000000-0E00FFFF   Game Pak SRAM            (up to 64 KB)
// 0E010000-0FFFFFFF   SRAM region mirrors / unused
func (b *Bus) Read8(addr uint32) uint8 {
	// We can use the first 8 bits to check the region
	switch addr >> 24 {
	case 0x00:
		if addr < 0x4000 {
			return uint8(b.memory.Bios[addr])
		}
	// mirrored every 0x400 bytes
	case 0x02:
		return uint8(b.memory.EWRam[addr&0x3FFFF])
	// mirrored every 0x8000 bytes
	case 0x03:
		return uint8(b.memory.IWRam[addr&0x7FFF])
	case 0x04:
		// ToDo: Handle individual behavior based on register type
		// Impl a handler and call it here instead of directly accessing memory loc
		if addr >= 0x04000000 && addr <= 0x04000007 {
			return b.ppu.ReadPPU(addr)
		}
		offset := addr - 0x04000000
		if offset < 0x400 {
			return uint8(b.memory.IORegion[offset])
		}
	// mirrored every 0x400 bytes
	case 0x05:
		return uint8(b.memory.PaletteRAMRegion[addr&0x3FF])
	case 0x06:
		// VRAMRegion is total 96kb, however GBA uses a 128kb mapping
		// The last 32 kb duplicate the previous 32 kb (64 + 32)
		offset := addr & 0x1FFFF
		// Check if offset falls in the duplicate region
		if offset >= 0x18000 { // >96kb
			offset -= 0x8000 // Subtract 32kb
		}
		return uint8(b.memory.VRAMRegion[offset])
	// mirrores every 0x400 bytes
	case 0x07:
		return uint8(b.memory.OAMRegion[addr&0x3FF])
	// 32 bit address space for GamePakROMRegion x 1024 x 1024 = 33,554,432 = 2^{25}
	case 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D:
		offset := addr & 0x1FFFFFF
		return uint8(b.memory.GamePakROMRegion[offset])
	case 0xE, 0xF:
		offset := addr & 0xFFFF
		return uint8(b.memory.GamePakSaveRegion[offset])
	}
	return 0
}

// Reads should be half word aligned (addresses should be divisible by 2)
// ARM7TDMI uses little-endian addressing
func (b *Bus) Read16(addr uint32) uint16 {
	// Clear the last bit, this would make it half word aligned
	addr &^= 1
	b0 := b.Read8(addr)
	b1 := b.Read8(addr + 1)

	// lsb should go first
	return uint16(b0) | (uint16(b1) << 8)
}

// Reads should be word aligned
func (b *Bus) Read32(addr uint32) uint32 {
	// clear the last 2 bits to make it divisible by 4
	addr &^= 0x3

	// Lowest memory address contains the LSB
	hw0 := b.Read16(addr)
	hw1 := b.Read16(addr + 2)

	return uint32(hw0) | uint32(hw1)<<16
}

// BIOS -> Write only
// EWRAM, IWRAM -> Direct write
func (b *Bus) Write8(addr uint32, val uint8) {
	switch addr >> 24 {
	case 0x02:
		b.memory.EWRam[addr&0x3FFFF] = val
	case 0x03:
		b.memory.IWRam[addr&0x7FFF] = val
	case 0x05:
		// PaletteRamRegion writes the value also into the half word aligned byte to which we are writing to
		// figure out the offset within the region
		offset := addr & 0x3FFF
		// half word align
		offset &= ^uint32(1)
		b.memory.PaletteRAMRegion[offset] = val
	case 0x06:
		offset := addr & 0x1FFFF
		if offset >= 0x18000 { // >96kb
			offset -= 0x8000 // Subtract 32kb
		}
		// TODO: handle assignment based on the PPU mode
	case 0x0E, 0x0F:
		// TODO: save data to the cartridge
	}
}

func (b *Bus) Write32(addr uint32, val uint32) {
	// word align the given addr and call write16 twice
	addr &^= 3
	// since little endian, lower hw first
	b.Write16(addr, uint16(val))
	b.Write16(addr+2, uint16(val>>16))
}

func (b *Bus) Write16(addr uint32, val uint16) {
	addr &^= 1
	switch addr >> 24 {
	// clear out the last bit to half word align it
	case 0x02:
		offset := addr & 0x3FFFF
		b.memory.EWRam[offset] = byte(val)
		b.memory.EWRam[offset+1] = byte(val >> 8)
	case 0x03:
		offset := addr & 0x7FFF
		b.memory.IWRam[offset] = byte(val)
		b.memory.IWRam[offset+1] = byte(val >> 8)
	case 0x04:
		switch addr {
		case 0x04000004:
			b.ppu.WritePPU(ppu.DISPSTATAddr, val)
		case 0x04000006:
			b.ppu.WritePPU(ppu.VCOUNTAddr, val)
		}
	case 0x05:
		offset := addr & 0x3FFF
		b.memory.PaletteRAMRegion[offset] = byte(val)
		b.memory.PaletteRAMRegion[offset+1] = byte(val)
	case 0x06:
		offset := addr & 0x1FFFF
		if offset >= 0x18000 {
			offset -= 0x8000
		}
		// TODO: Handle assigment based on PPU mode
	case 0x0E, 0x0F:
		// TODO: Save data to the cartridge
	}
}
