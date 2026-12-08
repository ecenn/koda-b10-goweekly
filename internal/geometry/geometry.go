package geometry

import (
	"errors"
	"fmt"
	"math"
)

type Geometry interface {
	Area() float64
	Volume() float64
}

type Cube struct {
	Side float64
}

type Tube struct {
	Radius float64
	Height float64
}

func (c Cube) Area() float64 {
	return 6 * c.Side * c.Side
}

func (c Cube) Volume() float64 {
	return c.Side * c.Side * c.Side
}

func (t Tube) Area() float64 {
	return 2 * math.Pi * t.Radius * (t.Radius + t.Height)
}

func (t Tube) Volume() float64 {
	return math.Pi * t.Radius * t.Radius * t.Height
}

type Data struct {
	Cube Cube
	Tube Tube
}

func Calculate(list Data) {
	// error handling
	if list.Cube.Side == 0.0 {
		err := errors.New("cube's side cannot be zero")
		fmt.Printf("Error: %s", err)
		return
	}
	if list.Tube.Radius == 0.0 || list.Tube.Height == 0.0 {
		err := errors.New("tube's radius or height cannot be zero")
		fmt.Printf("Error: %s", err)
		return
	}

	// valid
	cArea := Geometry.Area(list.Cube)
	cVolume := Geometry.Volume(list.Cube)
	tArea := Geometry.Area(list.Tube)
	tVolume := Geometry.Volume(list.Tube)

	fmt.Printf("Cube with side length %.2f\nArea: %.2f\nVolume: %.2f\n", list.Cube.Side, cArea, cVolume)
	fmt.Printf("Tube with radius %.2f & height %.2f\nArea: %.2f\nVolume: %.2f\n", list.Tube.Radius, list.Tube.Height, tArea, tVolume)
}
