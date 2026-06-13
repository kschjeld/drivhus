package api

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kschjeld/drivhus/internal/grove"
	"periph.io/x/conn/v3/gpio"
)

// ensure that we've conformed to the `ServerInterface` with a compile-time check
var _ ServerInterface = (*Impl)(nil)

type Impl struct {
	valves  []Valve
	sensors []Sensor
	adc     *grove.GroveADC
}

func (i *Impl) SetADC(adc *grove.GroveADC) {
	i.adc = adc
}

type Valve struct {
	pin         gpio.PinIO
	description string
}

func (i *Impl) AddValve(pin gpio.PinIO, description string) {
	i.valves = append(i.valves, Valve{pin, description})
}

type Sensor struct {
	channel            int
	description        string
	sensorReadInterval int
}

func (i *Impl) AddSensor(channel int, description string, sensorReadInterval int) {
	i.sensors = append(i.sensors, Sensor{channel, description, sensorReadInterval})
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

func (i *Impl) PostValvesValveOpenDuration(c *gin.Context, valve int, duration int) {
	if valve < 0 || valve >= len(i.valves) {
		c.JSON(400, ErrorResponse{Message: "Invalid valve index"})
		return
	}

	v := i.valves[valve]

	if err := v.pin.Out(gpio.High); err != nil {
		c.JSON(500, ErrorResponse{Message: "Failed to open valve"})
		return
	}

	go func() {
		// Close the valve after the specified duration
		time.Sleep(time.Duration(duration) * time.Second)
		v.pin.Out(gpio.Low)
	}()

	c.JSON(200, map[string]string{"message": fmt.Sprintf("Valve %d '%s' opened for %d seconds", valve, v.description, duration)})
}

func (i *Impl) GetSensors(c *gin.Context) {
	var response []map[string]string
	for idx, sensor := range i.sensors {
		response = append(response, map[string]string{
			"id":          fmt.Sprintf("%d", idx),
			"description": sensor.description,
		})
	}

	c.JSON(200, response)
}

func (i *Impl) GetSensorsSensorSense(c *gin.Context, sensor int) {
	if sensor < 0 || sensor >= len(i.sensors) {
		c.JSON(400, ErrorResponse{Message: "Invalid sensor index"})
		return
	}
	s := i.sensors[sensor]

	var vals uint16
	num := 5
	for range num {
		raw, _ := i.adc.ReadRaw(0)
		vals = vals + raw
		time.Sleep(time.Duration(s.sensorReadInterval) * time.Second)
	}
	avgVal := vals / uint16(num)

	c.JSON(200, map[string]interface{}{
		"sensor":      sensor,
		"description": s.description,
		"raw":         avgVal,
	})
}
