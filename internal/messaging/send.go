package messaging

import (
	"errors"

	"github.com/go-rod/rod"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

var (
	ErrMessageButtonNotFound = errors.New("message button not found")
	ErrNotConnected          = errors.New("not connected to this profile")
)

func SendMessage(page *rod.Page, profileURL, message string) error {
	// Navigate to profile
	page.MustNavigate(profileURL)
	page.MustWaitLoad()
	stealth.HumanPause(2000, 3000)

	// Scroll to see the page
	stealth.ScrollHuman(page)
	stealth.HumanPause(1000, 2000)

	// Find Message button
	msgSelectors := []string{
		"button[aria-label*='Message']",
		"button:has-text('Message')",
		"a[href*='/messaging/compose']",
	}

	var msgBtn *rod.Element
	var err error
	for _, selector := range msgSelectors {
		msgBtn, err = page.Element(selector)
		if err == nil && msgBtn != nil {
			break
		}
	}

	if msgBtn == nil {
		return ErrMessageButtonNotFound
	}

	// Move mouse to button
	box, err := msgBtn.Eval(`() => {
		const rect = this.getBoundingClientRect();
		return { x: rect.x + rect.width/2, y: rect.y + rect.height/2 };
	}`)
	if err == nil && box != nil {
		x := box.Value.Get("x").Num()
		y := box.Value.Get("y").Num()
		stealth.MoveMouseHuman(page, x, y, x, y)
		stealth.HumanPause(300, 600)
	}

	// Click Message button
	msgBtn.MustClick()
	stealth.HumanPause(2000, 3000)

	// Wait for message dialog to appear
	// LinkedIn message interface selectors
	msgInputSelectors := []string{
		"div[contenteditable='true'][role='textbox']",
		"textarea[placeholder*='message']",
		"div.msg-form__contenteditable",
		"div[data-placeholder*='message']",
	}

	var msgInput *rod.Element
	for _, selector := range msgInputSelectors {
		msgInput, err = page.Element(selector)
		if err == nil && msgInput != nil {
			break
		}
	}

	if msgInput == nil {
		return errors.New("message input not found")
	}

	// Type message with human-like behavior
	stealth.HumanPause(500, 1000)
	msgInput.MustFocus()
	stealth.HumanPause(300, 600)

	// For contenteditable divs, we need to set innerHTML or use input
	// Try typing character by character - use the actual selector that worked
	selector := ""
	for _, s := range msgInputSelectors {
		el, err := page.Element(s)
		if err == nil && el != nil {
			selector = s
			break
		}
	}

	if selector != "" {
		// Check if it's contenteditable
		isContentEditable, _ := page.Eval(`() => {
			const el = document.querySelector('` + selector + `');
			return el && el.contentEditable === 'true';
		}`)

		if isContentEditable != nil && isContentEditable.Value.Bool() {
			stealth.TypeHumanContentEditable(page, selector, message)
		} else {
			stealth.TypeHuman(page, selector, message)
		}
	} else {
		// Fallback: use JavaScript to set content
		page.MustEval(`(msg) => {
			const el = document.querySelector('div[contenteditable="true"][role="textbox"]');
			if (el) {
				el.innerText = msg;
				el.dispatchEvent(new Event('input', { bubbles: true }));
			}
		}`, message)
	}
	stealth.HumanPause(1000, 2000)

	// Find and click Send button
	sendSelectors := []string{
		"button[aria-label*='Send']",
		"button[data-control-name='send']",
		"button.msg-form__send-button",
		"button:has-text('Send')",
	}

	for _, selector := range sendSelectors {
		sendBtn, err := page.Element(selector)
		if err == nil && sendBtn != nil {
			stealth.HumanPause(500, 1000)
			sendBtn.MustClick()
			stealth.HumanPause(2000, 3000)
			return nil
		}
	}

	return errors.New("send button not found")
}

func DetectAcceptedConnections(page *rod.Page) ([]string, error) {
	// Navigate to My Network / Connections page
	page.MustNavigate("https://www.linkedin.com/mynetwork/")
	page.MustWaitLoad()
	stealth.HumanPause(2000, 3000)

	stealth.ScrollHuman(page)
	stealth.HumanPause(1000, 2000)

	// Find connection requests that were accepted
	// This is a simplified approach - in reality, you'd need to check
	// the connections page or notifications
	var profileURLs []string

	// Look for "Message" buttons which indicate accepted connections
	msgButtons, err := page.Elements("button[aria-label*='Message']")
	if err == nil {
		for _, btn := range msgButtons {
			// Try to find the associated profile link
			parent, err := btn.Parent()
			if err == nil {
				link, err := parent.Element("a[href*='/in/']")
				if err == nil {
					href, err := link.Attribute("href")
					if err == nil && href != nil {
						profileURLs = append(profileURLs, *href)
					}
				}
			}
		}
	}

	return profileURLs, nil
}
