package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kschjeld/drivhus/internal/api"
	"github.com/kschjeld/drivhus/internal/grove"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/host/v3"
)

func main() {
	log.Printf("Drivhus API\n")

	// Initialize periph host drivers
	if _, err := host.Init(); err != nil {
		log.Fatal(err)
	}

	// Create API impl instance
	server := &api.Impl{}

	// Look up GPIO18 by name
	valve1 := gpioreg.ByName("GPIO18")
	if valve1 == nil {
		log.Fatal("failed to find GPIO18")
	}
	if err := valve1.Out(gpio.Low); err != nil {
		log.Fatal(err)
	}
	server.AddValve(valve1, "Main water valve")

	// Analog sensor are connected grove hat via i2c bus
	bus, err := i2creg.Open("") // opens /dev/i2c-1
	if err != nil {
		log.Fatal(err)
	}
	defer bus.Close()
	server.SetADC(grove.NewGroveADC(bus))

	server.AddSensor(0, "Moisture sensor", 2)

	r := gin.Default()
	api.RegisterHandlers(r, server)

	// And we serve HTTP until the world ends.

	s := &http.Server{
		Handler: r,
		Addr:    "0.0.0.0:8080",
	}

	// And we serve HTTP until the world ends.
	log.Fatal(s.ListenAndServe())

}
