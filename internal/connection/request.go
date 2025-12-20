package connection

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-rod/rod"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

var (
	ErrAlreadyConnected      = errors.New("already connected")
	ErrConnectButtonNotFound = errors.New("connect button not found")
	ErrNoteTooLong           = errors.New("note exceeds character limit")
)

const MaxNoteLength = 300

func SendConnectionRequest(page *rod.Page, profileURL, note string) error {
	fmt.Printf("DEBUG: Navigating to profile: %s\n", profileURL)
	// Navigate to profile
	page.MustNavigate(profileURL)
	page.MustWaitLoad()
	stealth.HumanPause(2000, 3000)

	fmt.Println("DEBUG: Scrolling to see the page")
	// Scroll to see the page
	stealth.ScrollHuman(page)
	stealth.HumanPause(1000, 2000)

	// Find Connect/Add/Follow button - multiple selectors for robustness
	connectSelectors := []string{
		// Current LinkedIn UI selectors (2024)
		"button[aria-label*='Invite']",
		"button:has-text('Invite')",
		"span:has-text('Invite')",
		"button[aria-label*='Connect']",
		"button:has-text('Connect')",
		"span:has-text('Connect')",
		"button[aria-label*='Add']",
		"button:has-text('Add')",
		"span:has-text('Add')",
		"button[aria-label*='Follow']",
		"button:has-text('Follow')",
		"span:has-text('Follow')",
		"button.pvs-profile-actions__action",
		// More generic selectors
		"button[data-test-id*='connect']",
		"button[data-test-id*='add']",
		"button[data-test-id*='follow']",
		"button[data-test-id*='invite']",
		"div[data-test-id*='connect'] button",
		"div[data-test-id*='add'] button",
		"div[data-test-id*='follow'] button",
		"div[data-test-id*='invite'] button",
		// Try finding any button in the actions area
		"div.pvs-profile-actions button",
		"section.pv-top-card--list button",
		// New LinkedIn UI selectors
		"div[data-control-name='connect'] button",
		"div[data-control-name='add'] button",
		"div[data-control-name='follow'] button",
		"div[data-control-name='invite'] button",
	}

	var connectBtn *rod.Element
	var err error
	fmt.Println("DEBUG: Waiting for action buttons to load")
	page.MustWaitElementsMoreThan("button, div.pvs-profile-actions", 0)
	stealth.HumanPause(1000, 2000)

	fmt.Println("DEBUG: Looking for connect/add/follow button")
	for _, selector := range connectSelectors {
		fmt.Printf("DEBUG: Trying selector: %s\n", selector)
		connectBtn, err = page.Timeout(5000).Element(selector) // 5 second timeout
		if err == nil && connectBtn != nil {
			// Verify it's actually a Connect/Add/Follow button
			text := strings.ToLower(connectBtn.MustText())
			fmt.Printf("DEBUG: Found button with text: '%s'\n", text)
			if strings.Contains(text, "connect") || strings.Contains(text, "add") || strings.Contains(text, "follow") {
				fmt.Println("DEBUG: Button matches criteria")
				break
			} else {
				fmt.Println("DEBUG: Button does not match criteria")
			}
		} else {
			fmt.Printf("DEBUG: Selector %s failed or not found: %v\n", selector, err)
		}
	}

	if connectBtn == nil {
		// Check if already connected (Message button present)
		if page.MustHas("button[aria-label*='Message']") {
			fmt.Println("DEBUG: already connected (Message button found)")
			return ErrAlreadyConnected
		}
		fmt.Println("DEBUG: connect/add button not found using selectors")
		return ErrConnectButtonNotFound
	}

	fmt.Println("DEBUG: Found connect/add button with text:", connectBtn.MustText())

	// Move mouse to button with human-like movement
	box, err := connectBtn.Eval(`() => {
		const rect = this.getBoundingClientRect();
		return { x: rect.x + rect.width/2, y: rect.y + rect.height/2 };
	}`)
	if err == nil && box != nil {
		x := box.Value.Get("x").Num()
		y := box.Value.Get("y").Num()
		stealth.MoveMouseHuman(page, x, y, x, y)
		stealth.HumanPause(300, 600)
	}

	// Click Connect/Add button
	fmt.Println("DEBUG: Clicking connect/add button")
	connectBtn.MustClick()
	stealth.HumanPause(500, 1000)

	// If clicking "Add" opened a dropdown menu, try selecting the "Connect" option
	fmt.Println("DEBUG: Checking for menu after click")
	menuConnect, _ := page.Element("div[role='menu'] button:has-text('Connect'), div[role='menu'] span:has-text('Connect'), li:has-text('Connect'), ul[role='menu'] li:has-text('Connect')")
	if menuConnect != nil {
		fmt.Println("DEBUG: Found 'Connect' in menu, clicking it")
		stealth.HumanPause(300, 600)
		menuConnect.MustClick()
		fmt.Println("DEBUG: Clicked menu connect")
		stealth.HumanPause(800, 1200)
	} else {
		fmt.Println("DEBUG: No menu connect found")
	}

	// Check if a note dialog appears (textarea) or a confirmation dialog appears
	noteDialog, err := page.Element("div[role='dialog'] textarea, div.artdeco-modal textarea")
	if err == nil && noteDialog != nil {
		fmt.Println("DEBUG: Note dialog appeared")
		// Add note if provided
		if note != "" {
			if len(note) > MaxNoteLength {
				return ErrNoteTooLong
			}

			stealth.HumanPause(500, 1000)
			stealth.TypeHuman(page, "div[role='dialog'] textarea, div.artdeco-modal textarea", note)
			stealth.HumanPause(500, 1000)
		}

		// Find and click Send/Connect/Done button inside dialog
		sendSelectors := []string{
			"button[aria-label*='Send']",
			"button:has-text('Send')",
			"button:has-text('Connect')",
			"button:has-text('Done')",
			"button:has-text('Send now')",
			"button.artdeco-button--primary",
		}

		sent := false
		for _, selector := range sendSelectors {
			sendBtn, err := page.Element(selector)
			if err == nil && sendBtn != nil {
				fmt.Println("DEBUG: Clicking dialog button with selector:", selector)
				stealth.HumanPause(500, 1000)
				sendBtn.MustClick()
				stealth.HumanPause(2000, 3000)
				sent = true
				break
			}
		}
		if !sent {
			fmt.Println("DEBUG: dialog present but no send/connect button found")
		}
	} else {
		// No textarea dialog - check for a confirmation dialog with a button or immediate change in status
		fmt.Println("DEBUG: No note dialog detected; checking for confirmation buttons or pending state")
		stealth.HumanPause(800, 1400)

		// Look for a confirmation button in any dialog (Connect/Send/Done)
		confirmSelectors := []string{
			"div[role='dialog'] button:has-text('Connect')",
			"div[role='dialog'] button:has-text('Send')",
			"div[role='dialog'] button:has-text('Done')",
			"button:has-text('Connect')",
		}
		clickedConfirm := false
		for _, sel := range confirmSelectors {
			btn, _ := page.Element(sel)
			if btn != nil {
				fmt.Println("DEBUG: Clicking confirmation button with selector:", sel)
				stealth.HumanPause(300, 600)
				btn.MustClick()
				stealth.HumanPause(1000, 1600)
				clickedConfirm = true
				break
			}
		}

		// If no explicit confirm button, check for pending/accepted state
		if !clickedConfirm {
			if page.MustHas("button[aria-label*='Pending'], span:has-text('Pending'), button[aria-label*='Message']") {
				fmt.Println("DEBUG: Connection likely sent (Pending/Message detected)")
				stealth.HumanPause(500, 800)
			} else {
				fmt.Println("DEBUG: No confirmation button found and no pending state detected")
			}
		}
	}

	// Final sanity check: look for pending/accepted state after attempting to send
	fmt.Println("DEBUG: Final sanity check")
	if page.MustHas("button[aria-label*='Pending'], span:has-text('Pending')") || page.MustHas("button[aria-label*='Message']") {
		fmt.Println("DEBUG: Connection state changed (pending/accepted)")
		stealth.HumanPause(500, 800)
	} else {
		fmt.Println("DEBUG: Connection state did not change after send attempt")
	}

	fmt.Println("DEBUG: SendConnectionRequest completed")
	return nil
}

func CheckConnectionStatus(page *rod.Page, profileURL string) (string, error) {
	page.MustNavigate(profileURL)
	page.MustWaitLoad()
	stealth.HumanPause(2000, 3000)

	// Check for Message button (accepted)
	if page.MustHas("button[aria-label*='Message']") {
		return "accepted", nil
	}

	// Check for Pending status
	if page.MustHas("button[aria-label*='Pending'], span:has-text('Pending')") {
		return "pending", nil
	}

	// Check for Connect/Add button (not connected)
	if page.MustHas("button[aria-label*='Connect'], button[aria-label*='Add'], button:has-text('Add'), button:has-text('Connect')") {
		return "not_connected", nil
	}

	return "unknown", nil
}
