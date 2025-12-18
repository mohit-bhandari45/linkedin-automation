package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

func ScrollHuman(page *rod.Page) {
	steps := rand.Intn(5) + 5 // 5–10 scrolls

	for i := 0; i < steps; i++ {
		delta := rand.Intn(300) + 100 // 100–400px

		page.MustEval(`(delta) => {
			window.scrollBy(0, delta)
		}`, delta)

		time.Sleep(time.Duration(rand.Intn(600)+300) * time.Millisecond)

		if rand.Float64() < 0.2 {
			back := rand.Intn(150) + 50

			page.MustEval(`(back) => {
				window.scrollBy(0, -back)
			}`, back)

			time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)
		}
	}
}