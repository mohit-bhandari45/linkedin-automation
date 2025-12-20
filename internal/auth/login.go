package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/joho/godotenv"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTwoFactor          = errors.New("2FA detected")
	ErrCaptcha            = errors.New("captcha detected")
)

func Login(page *rod.Page) error {
	envMap, err := godotenv.Read()
	if err != nil {
		// .env file not found, try environment variables
	}

	email := envMap["LINKEDIN_EMAIL"]
	password := envMap["LINKEDIN_PASSWORD"]

	// Remove quotes if present
	email = strings.Trim(email, `"`)
	password = strings.Trim(password, `"`)

	if email == "" {
		email = os.Getenv("LINKEDIN_EMAIL")
		email = strings.Trim(email, `"`)
	}
	if password == "" {
		password = os.Getenv("LINKEDIN_PASSWORD")
		password = strings.Trim(password, `"`)
	}

	if email == "" || password == "" {
		return ErrInvalidCredentials
	}

	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()
	page.MustActivate()

	stealth.HumanPause(1200, 2000)

	stealth.TypeHuman(page, "input#username", email)
	stealth.HumanPause(300, 600)
	stealth.TypeHuman(page, "input#password", password)
	stealth.HumanPause(300, 600)

	page.Keyboard.Press(input.Enter)
	time.Sleep(5 * time.Second) // Wait longer for page to load

	// Check for captcha - if found, wait for user to solve it manually
	if page.MustHas("iframe[src*='captcha'], div.recaptcha, #captcha") {
		// Wait up to 2 minutes for user to solve captcha manually
		// User should solve it in the browser window
		for i := 0; i < 120; i++ {
			time.Sleep(1 * time.Second)
			// Check if captcha is gone and login succeeded
			if page.MustHas("input[placeholder*='Search'], nav.global-nav") {
				return nil // Login successful after captcha
			}
			if page.MustHas("div.alert.error, div#error-for-username") {
				return ErrInvalidCredentials
			}
		}
		return ErrCaptcha // Timeout waiting for captcha
	}

	// 2FA / Security checkpoint
	if page.MustHas("input[name='pin'], input[name='challengeId']") {
		return ErrTwoFactor
	}

	// Wrong credentials
	if page.MustHas("div.alert.error, div#error-for-username") {
		return ErrInvalidCredentials
	}

	// Login success heuristic
	if page.MustHas("input[placeholder*='Search'], nav.global-nav") {
		return nil
	}

	fmt.Println("Mohit Is")

	return ErrInvalidCredentials
}
