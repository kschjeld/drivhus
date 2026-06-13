package main

import (
	"log"
	"time"
	"fmt"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/host/v3"
)

func main() {
	// Initialize periph host drivers
	if _, err := host.Init(); err != nil {
		log.Fatal(err)
	} else {
	   fmt.Printf("init ok")
	}

	// Look up GPIO18 by name
	pin := gpioreg.ByName("GPIO18")
	if pin == nil {
		log.Fatal("failed to find GPIO18")
	} else {
		fmt.Printf("ByName ok")
	}

	// Set pin as output, starting LOW
	if err := pin.Out(gpio.Low); err != nil {
		log.Fatal(err)
	} else {
		fmt.Printf("pin out ok")
	}

	log.Println("Blinking GPIO18 every 3 seconds...")

	state := gpio.Low
	for {
		time.Sleep(3 * time.Second)

		// Flip state
		if state == gpio.Low {
			state = gpio.High
		} else {
			state = gpio.Low
		}

		if err := pin.Out(state); err != nil {
			log.Fatal(err)
		}

		log.Printf("GPIO18 -> %v", state)
	}
}
