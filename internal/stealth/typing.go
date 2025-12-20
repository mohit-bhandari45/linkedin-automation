package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

func randomKeyDelay() {
	delay := rand.Intn(120) + 40 // 40–160ms per key
	time.Sleep(time.Duration(delay) * time.Millisecond)
}

func TypeHuman(page *rod.Page, selector string, text string) {
	el := page.MustElement(selector)
	el.MustFocus()

	for _, ch := range text {
		el.MustInput(string(ch))
		randomKeyDelay()

		if rand.Float64() < 0.08 {
			time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)
		}
	}
}

func TypeHumanWithMistakes(page *rod.Page, selector string, text string) {
	el := page.MustElement(selector)
	el.MustFocus()

	for _, ch := range text {
		if rand.Float64() < 0.05 {
			el.MustInput(string('a' + rune(rand.Intn(26))))
			randomKeyDelay()
			page.Keyboard.Press(input.Backspace)
			randomKeyDelay()
		}

		el.MustInput(string(ch))
		randomKeyDelay()

		if rand.Float64() < 0.08 {
			time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)
		}
	}
}

// TypeHumanContentEditable types into a contenteditable div
func TypeHumanContentEditable(page *rod.Page, selector string, text string) {
	el := page.MustElement(selector)
	el.MustFocus()
	HumanPause(200, 400)

	// For contenteditable, use JavaScript to insert text character by character
	for _, ch := range text {
		page.MustEval(`(selector, char) => {
			const el = document.querySelector(selector);
			if (el) {
				el.textContent += char;
				el.dispatchEvent(new Event('input', { bubbles: true }));
			}
		}`, selector, string(ch))
		randomKeyDelay()

		if rand.Float64() < 0.08 {
			time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)
		}
	}
}