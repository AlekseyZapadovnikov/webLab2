package service

import "fmt"

type DotChecker struct {
	Dots []Dot
}

func NewDotChecker(Dots []Dot) *DotChecker {
	return &DotChecker{Dots: Dots}
}

type Checker interface {
	check(Dot, int) bool
}

// по хорошему было бы написать прямо вот тут, на месте коментария интерфейс Checker
// с методом check(Dot, r int) bool
// и реализовать его в отдельных структурах для каждой из фигур
// таким образом мы бы уменьшели связность кода и повысили его расширяемость, тк наша+е приложение умело бы
// работать с разными графиками, мы бы просто создавали объекс графика по уравнениям НО
// это слишком много кода, а лаба маленькая, поэтому вот так
func (dc *DotChecker) IsDotInArea(dt Dot, r float64) bool {
	x, y := dt.GetX(), dt.GetY()

	// первая четверть (y =)
	if x >= 0 && y >= 0 {// первая четверть
		return y <= r - x
	} else if x >= 0 && y <= 0 { // вторая четверть
		return x <= r && y >= -1*r
	} else if x <= 0 && y <= 0 {
		return x*x + y*y < r*r / 4
	}
	return false
}

func (dc *DotChecker) GetDots() []Dot {
	return dc.Dots
}

func (dc *DotChecker) AddDot(Dot Dot) {
	dc.Dots = append(dc.Dots, Dot)
}

func (dc *DotChecker) GivDot(ind int) (Dot, error) {
	if ind >= len(dc.Dots) || ind < 0 {
		return Dot{}, fmt.Errorf("error = %v, you gave incorrect index", ErrNoDot)
	}
	return dc.Dots[ind], nil
}

func (dc *DotChecker) LastDot() (Dot, error) {
	Dot, _ := dc.GivDot(dc.giveLength()-1)
	return Dot, nil
}

func (dc *DotChecker) giveLength() int {
	return len(dc.Dots)
}
