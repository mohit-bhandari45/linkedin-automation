package stealth

import (
	"math/rand"

	"github.com/go-rod/rod"
)

// HoverRandomElement hovers over a random element on the page
func HoverRandomElement(page *rod.Page) error {
	elements, err := page.Elements("a, button, div[role='button']")
	if err != nil || len(elements) == 0 {
		return err
	}

	// Select random element
	randomIdx := rand.Intn(len(elements))
	target := elements[randomIdx]

	box, err := target.Eval(`() => {
		const rect = this.getBoundingClientRect();
		return { x: rect.x + rect.width/2, y: rect.y + rect.height/2 };
	}`)
	if err != nil {
		return err
	}

	// Move mouse to element with human-like movement
	centerX := box.Value.Get("x").Num()
	centerY := box.Value.Get("y").Num()

	// Start from random position
	startX := centerX + (rand.Float64()*200 - 100)
	startY := centerY + (rand.Float64()*200 - 100)

	MoveMouseHuman(page, startX, startY, centerX, centerY)
	HumanPause(500, 1500)

	// Hover for a bit
	HumanPause(300, 800)

	// Sometimes move cursor away slightly
	if rand.Float64() < 0.3 {
		wanderX := centerX + (rand.Float64()*50 - 25)
		wanderY := centerY + (rand.Float64()*50 - 25)
		MoveMouseHuman(page, centerX, centerY, wanderX, wanderY)
		HumanPause(200, 500)
	}

	return nil
}

// HoverOverElement hovers over a specific element
func HoverOverElement(page *rod.Page, selector string) error {
	el, err := page.Element(selector)
	if err != nil {
		return err
	}

	box, err := el.Eval(`() => {
		const rect = this.getBoundingClientRect();
		return { x: rect.x + rect.width/2, y: rect.y + rect.height/2 };
	}`)
	if err != nil {
		return err
	}

	centerX := box.Value.Get("x").Num()
	centerY := box.Value.Get("y").Num()

	// Random starting position
	startX := centerX + (rand.Float64()*100 - 50)
	startY := centerY + (rand.Float64()*100 - 50)

	MoveMouseHuman(page, startX, startY, centerX, centerY)
	HumanPause(300, 800)

	return nil
}

// WanderMouse moves mouse cursor in a wandering pattern
func WanderMouse(page *rod.Page) {
	// Get viewport dimensions
	viewport := page.MustEval(`() => ({ width: window.innerWidth, height: window.innerHeight })`)
	width := int(viewport.Get("width").Num())
	height := int(viewport.Get("height").Num())

	// Random starting position
	startX := rand.Float64() * float64(width)
	startY := rand.Float64() * float64(height)

	// Make 3-5 random movements
	steps := rand.Intn(3) + 3
	for i := 0; i < steps; i++ {
		endX := rand.Float64() * float64(width)
		endY := rand.Float64() * float64(height)

		MoveMouseHuman(page, startX, startY, endX, endY)
		HumanPause(200, 600)

		startX = endX
		startY = endY
	}
}

