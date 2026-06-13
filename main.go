package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kschjeld/drivhus/internal/api"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/host/v3"
)

func main() {
	log.Printf("Drivhus API\n")

	// Initialize periph host drivers
	if _, err := host.Init(); err != nil {
		log.Fatal(err)
	}

	// Look up GPIO18 by name
	valve1 := gpioreg.ByName("GPIO18")
	if valve1 == nil {
		log.Fatal("failed to find GPIO18")
	}

	// Set pin as output, starting LOW
	if err := valve1.Out(gpio.Low); err != nil {
		log.Fatal(err)
	}

	// Create API impl instance
	server := &api.Impl{}
	server.AddValve(valve1, "Main water valve")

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
