package service

import "time"

type Dot struct {
	x float64
	y float64
	Hit bool
	CurTime time.Time
	ExecTime time.Duration
}

func NewDot(x, y float64) Dot {
	return Dot{x: x, y: y, CurTime: time.Now()}
}

func (d *Dot) GetX() float64 {
	return d.x
}

func (d *Dot) GetY() float64 {
	return d.y
}