package cpu

import (
	"os"

	"goemu/config"
	"goemu/logger"
)

// Memory regions available according to https://rust-console.github.io/gbatek-gbaonly/#gbamemorymap

var memory *Memory

func NewMemory() *Memory {
	if memory == nil {
		memory = &Memory{}
	}
	return memory
}

type MemoryRegions uint32

const (
	BiosRegion MemoryRegions = 0x00000000
	// External work RAM
	EWRAMRegion MemoryRegions = 0x02000000
	// Internal work RAM
	IWRAMRegion       MemoryRegions = 0x03000000
	IORegion          MemoryRegions = 0x04000000
	PaletteRAMRegion  MemoryRegions = 0x05000000
	VRAMRegion        MemoryRegions = 0x06000000
	OAMRegion         MemoryRegions = 0x07000000
	GamePakROMRegion  MemoryRegions = 0x08000000
	GamePakSaveRegion MemoryRegions = 0x0E000000
)

type Memory struct {
	Bios              [0x4000]byte
	EWRam             [0x40000]byte
	IWRam             [0x8000]byte
	IORegion          [0x400]byte
	PaletteRAMRegion  [0x400]byte
	VRAMRegion        [0x18000]byte
	OAMRegion         [0x400]byte
	GamePakROMRegion  [0x2000000]byte
	GamePakSaveRegion [0x10000]byte
}

func (m *Memory) LoadBios() {
	log := logger.New()
	biosPath := config.NewConfig().BiosPath
	log.Debug("bios path", "path:", biosPath)
	biosFile, err := os.ReadFile(biosPath)
	if err != nil {
		panic("Failed to load BIOS file: " + err.Error())
	}
	copy(m.Bios[:], biosFile)
}
