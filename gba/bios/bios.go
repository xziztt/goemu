package bios

import (
	"os"

	"goemu/config"
	"goemu/logger"
)

type BIOS struct {
	Bios [16 * 1024]byte // load in the 16kb GBA bios
	Ptr  uint32          // pointer to the current instruction in the bios
}

func (b *BIOS) LoadBios() {
	log := logger.New()
	biosPath := config.NewConfig().BiosPath
	log.Debug("bios path", "path:", biosPath)
	biosFile, err := os.ReadFile(biosPath)
	if err != nil {
		panic("Failed to load BIOS file: " + err.Error())
	}
	copy(b.Bios[:], biosFile)
	b.Ptr = 0
}
