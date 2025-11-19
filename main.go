package main

import (
	"fmt"
	"math"
)

// interface yan berisi luas dan keliling
type Shape interface {
	Name() string
	Area() float64
	Perimeter() float64
}

// definisikan struct square
type Square struct {
	Side      float64
	ShapeName string
}

// definisikan struct Rectangle
type Rectangle struct {
	Length, Width float64
	ShapeName     string
}

// definisikan struct segitiga untuk asumsikan segitiga sama sisi
type Triangle struct {
	Base, Height float64
	ShapeName    string
}

// definisikan struct lingkaran
type Circle struct {
	Radius    float64
	ShapeName string
}

// definisikan struct trapesium
type Trapezium struct {
	Side1, Side2, Side3, Side4, Height float64
	ShapeName                          string
}

// implementasi metode area dan perimeter untuk Square
func (c Square) Area() float64 {
	return c.Side * c.Side
}
func (c Square) Perimeter() float64 {
	return 4 * c.Side
}
func (c Square) Name() string {
	return c.ShapeName
}

// implementasi metode area dan perimeter untuk Rectangle
func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Length + r.Width)
}
func (r Rectangle) Name() string {
	return r.ShapeName
}

// implementasi metode area  dan perimeter untuk segitiga asumsikan segitiga sama sisi
func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}
func (t Triangle) Perimeter() float64 {
	return 3 * t.Base
}
func (t Triangle) Name() string {
	return t.ShapeName
}

// implementasi metode area dan perimeter untuk lingkaran
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}
func (c Circle) Name() string {
	return c.ShapeName
}

// implementasi metode area dan perimeter untuk lingkaran
func (t Trapezium) Area() float64 {
	return 0.5 * (t.Side1 + t.Side2) * t.Height
}
func (t Trapezium) Perimeter() float64 {
	return t.Side1 + t.Side2 + t.Side3 + t.Side4
}
func (t Trapezium) Name() string {
	return t.ShapeName
}

func ProcessShape(sh Shape) {
	fmt.Printf("\nNama: %s\n", sh.Name())
	fmt.Printf("Luas: %.2f\n", sh.Area())
	fmt.Printf("Keliling %.2f\n", sh.Perimeter())
}
func main() {
	s := Square{Side: 5, ShapeName: "Persegi"}
	ProcessShape(s)

	r := Rectangle{Length: 10, Width: 5, ShapeName: "Persegi Panjang"}
	ProcessShape(r)

	t := Triangle{Base: 20, Height: 15, ShapeName: "Segitiga"}
	ProcessShape(t)

	c := Circle{Radius: 7, ShapeName: "Lingkaran"}
	ProcessShape(c)

	tr := Trapezium{Side1: 15, Side2: 10, Side3: 13, Side4: 13, Height: 12.75, ShapeName: "Trapesium"}
	ProcessShape(tr)
}
