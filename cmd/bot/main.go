package main

import (
	"log"

	// "github.com/go-rod/rod/lib/proto"
	"github.com/mohit-bhandari45/linkedin-automation/internal/browser"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

func main() {
	b, err := browser.Launch()
	if err != nil {
		log.Fatal(err)
	}

	page := b.MustPage("https://www.w3schools.com/html/")

	page.MustEvalOnNewDocument(`
		Object.defineProperty(navigator, "webdriver", {
			get: () => undefined
		})
	`)

	page.MustSetViewport(1366, 768, 1, false)
	page.MustWaitLoad()
	page.MustActivate()

	stealth.HumanPause(1200, 2000)

	/* Click check */
	// startX := 200.0
	// startY := 200.0

	// item := page.MustElement("a[href='html_symbols.asp']")

	// item.ScrollIntoView()

	// shape, err := item.Shape()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// box := shape.Box()

	// targetX := box.X + box.Width/2
	// targetY := box.Y + box.Height/2

	// page.Mouse.MustMoveTo(startX, startY)
	// stealth.HumanPause(300, 600)

	// stealth.MoveMouseWithCorrection(page, startX, startY, targetX, targetY)
	// page.Mouse.Click(proto.InputMouseButtonLeft, 1)

	/* Typing check */
	// stealth.TypeHumanWithMistakes(page, "input[name='firstname']", "Mohit")
	// stealth.HumanPause(500, 800)
	// stealth.TypeHumanWithMistakes(page, "input[name='lastname']", "Bhandari")

	/* Scroll check */
	stealth.ScrollHuman(page)

	select {}
}
