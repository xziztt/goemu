package gbatests

import (
	"testing"

	"goemu/gba/cpu"
	"goemu/gba/ppu"
)

func TestGBATests(t *testing.T) {
	memory := cpu.NewMemory()
	ppu := ppu.NewPPU()
	testCPU := cpu.CPU{
		Memory:    memory,
		Registers: cpu.NewRegisters(),
		Bus:       cpu.NewBus(memory, ppu),
		PPU:       ppu,
		Cycles:    0,
	}
	memory.LoadBios()
	// load bios into memory
	// testCPU.ResetWithBios()
	// since we only need to test arm instructions here, reset registers to post bios state
	testCPU.SetupWithoutBios()
	testCPU.LoadRom("./artifacts/arm.gba")
	t.Log("test")

	pcUnchanged := 0
	const maxSteps = 10000000
	var lastPC uint32
	for steps := 0; steps < maxSteps; steps += 1 {
		cycles := testCPU.Step()
		testCPU.PPU.Step(uint32(cycles))
		pc := testCPU.Registers.Common[cpu.PC]

		if pc == lastPC {
			pcUnchanged += 1

			if pcUnchanged > 10 {
				break
			}
		} else {
			pcUnchanged = 0
		}
		lastPC = pc
		t.Logf("step at: %d", steps)
	}
	for i := 0; i < 16; i++ {
		t.Logf("R%d = %08X", i, testCPU.Registers.Common[i])
	}
	if testCPU.Registers.Common[12] != 0 {
		t.Fatalf("arm.gba test failed with r12 %x", testCPU.Registers.Common[12])
	}
}
