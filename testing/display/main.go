package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"image"
	"io/ioutil"
	"log"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/devices/v3/ssd1306"
	"periph.io/x/host/v3"
)

// https://github.com/periph/cmd/blob/main/ssd1306/main.go

func main() {
	if err := mainErr(); err != nil {
		log.Fatal(err)
	}
}
func mainErr() error {
	i2cID := flag.String("i2c", "", "I²C bus to use")
	var hz physic.Frequency
	flag.Var(&hz, "hz", "I²C bus/SPI port speed")

	h := flag.Int("h", 64, "display height")
	w := flag.Int("w", 128, "display width")

	//text := flag.String("t", "periph is awesome", "text to display")

	verbose := flag.Bool("v", false, "verbose mode")
	flag.Parse()
	if !*verbose {
		log.SetOutput(ioutil.Discard)
	}
	log.SetFlags(log.Lmicroseconds)
	if flag.NArg() != 0 {
		return errors.New("unexpected argument, try -help")
	}

	if _, err := host.Init(); err != nil {
		return err
	}

	var s *ssd1306.Dev
	opts := ssd1306.Opts{W: *w, H: *h, Sequential: false, SwapTopBottom: false}

	c, err := i2creg.Open(*i2cID)
	if err != nil {
		return err
	}
	defer c.Close()
	if hz != 0 {
		if err = c.SetSpeed(hz); err != nil {
			return err
		}
	}
	if p, ok := c.(i2c.Pins); ok {
		// TODO(maruel): Print where the pins are located.
		log.Printf("Using pins SCL: %s  SDA: %s", p.SCL(), p.SDA())
	}
	s, err = ssd1306.NewI2C(c, &opts)
	if err != nil {
		return err
	}

	b, err := base64.StdEncoding.DecodeString("Qk3qGAAAAAAAADYAAAAoAAAARAAAAB8AAAABABgAAAAAALQYAADEDgAAxA4AAAAAAAAAAAA")
	img, format, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return err
	}

	fmt.Printf("Image: %s\n", format)

	err = s.Draw(s.Bounds(), img, image.Point{})
	if err != nil {
		return err
	}

	return s.Halt()
}
