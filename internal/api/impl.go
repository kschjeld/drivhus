package api

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"periph.io/x/conn/v3/gpio"
)

// ensure that we've conformed to the `ServerInterface` with a compile-time check
var _ ServerInterface = (*Impl)(nil)

type Valve struct {
	pin         gpio.PinIO
	description string
}

type Impl struct {
	valves []Valve
}

func (i *Impl) AddValve(pin gpio.PinIO, description string) {
	i.valves = append(i.valves, Valve{pin, description})
}

func (i *Impl) GetValves(c *gin.Context) {
	var response []map[string]string
	for idx, valve := range i.valves {
		response = append(response, map[string]string{
			"id":          fmt.Sprintf("%d", idx),
			"description": valve.description,
		})
	}

	c.JSON(200, response)
}

func (i *Impl) PostOpenValveDuration(c *gin.Context, valveNum int, duration int) {
	if valveNum < 0 || valveNum >= len(i.valves) {
		c.JSON(400, ErrorResponse{Message: "Invalid valve index"})
		return
	}

	valve := i.valves[valveNum]

	if err := valve.pin.Out(gpio.High); err != nil {
		c.JSON(500, ErrorResponse{Message: "Failed to open valve"})
		return
	}

	go func() {
		// Close the valve after the specified duration
		time.Sleep(time.Duration(duration) * time.Second)
		valve.pin.Out(gpio.Low)
	}()
}
