package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

func bezier(t, p0, p1, p2 float64) float64 {
	return math.Pow(1-t, 2)*p0 +
		2*(1-t)*t*p1 +
		math.Pow(t, 2)*p2
}

func MoveMouseHuman(page *rod.Page, startX, startY, endX, endY float64) {
	steps := rand.Intn(20) + 30 // 30–50 steps

	ctrlX := (startX+endX)/2 + rand.Float64()*100 - 50
	ctrlY := (startY+endY)/2 + rand.Float64()*100 - 50

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		x := bezier(t, startX, ctrlX, endX)
		y := bezier(t, startY, ctrlY, endY)

		page.Mouse.MustMoveTo(x, y)

		delay := rand.Intn(15) + 5
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}
}

func MoveMouseWithCorrection(page *rod.Page, startX, startY, endX, endY float64) {
	overshootX := endX + rand.Float64()*10 - 5
	overshootY := endY + rand.Float64()*10 - 5

	MoveMouseHuman(page, startX, startY, overshootX, overshootY)

	time.Sleep(time.Duration(rand.Intn(120)+80) * time.Millisecond)

	MoveMouseHuman(page, overshootX, overshootY, endX, endY)
}
