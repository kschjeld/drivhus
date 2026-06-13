package main

import (
    "encoding/binary"
    "fmt"
    "log"
    "time"

    "periph.io/x/conn/v3/i2c"
    "periph.io/x/conn/v3/i2c/i2creg"
    "periph.io/x/host/v3"
)

const (
    groveHatAddr = 0x04  // or 0x08 for MM32-based hats

    regRaw     = 0x10
    regVoltage = 0x20
    regRatio   = 0x30
)

type GroveADC struct {
    dev *i2c.Dev
}

func NewGroveADC(bus i2c.Bus) *GroveADC {
    return &GroveADC{dev: &i2c.Dev{Bus: bus, Addr: groveHatAddr}}
}

// readRegister reads a 16-bit value from a register + channel offset
func (g *GroveADC) readRegister(reg, channel int) (uint16, error) {
    addr := byte(reg + channel)
    rx := make([]byte, 2)
    if err := g.dev.Tx([]byte{addr}, rx); err != nil {
        return 0, err
    }
    return binary.LittleEndian.Uint16(rx), nil
}

func (g *GroveADC) ReadRaw(channel int) (uint16, error) {
    return g.readRegister(regRaw, channel)
}

func (g *GroveADC) ReadVoltage(channel int) (uint16, error) {
    return g.readRegister(regVoltage, channel)
}

func (g *GroveADC) ReadRatio(channel int) (uint16, error) {
    return g.readRegister(regRatio, channel)
}

func main() {
    if _, err := host.Init(); err != nil {
        log.Fatal(err)
    }

    bus, err := i2creg.Open("") // opens /dev/i2c-1
    if err != nil {
        log.Fatal(err)
    }
    defer bus.Close()

    adc := NewGroveADC(bus)

    for {
        raw, _ := adc.ReadRaw(0)
        mv, _ := adc.ReadVoltage(0)
        voltage := float64(mv) / 1000.0

        fmt.Printf("A0 → raw: %4d  voltage: %.3fV\n", raw, voltage)
        time.Sleep(time.Second)
    }
}
