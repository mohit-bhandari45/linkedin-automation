package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

func Launch() (*rod.Browser, error) {
	l := launcher.New().
		Leakless(false).
		Headless(false).
		Set("disable-blink-features", "AutomationControlled").
		Set("user-agent", stealth.RandomUserAgent()).
		Set("lang", stealth.RandomLanguage())

	url := l.MustLaunch()
	browser := rod.New().ControlURL(url).MustConnect()

	return browser, nil
}

func SetupFingerprintMasking(page *rod.Page) error {
	script := stealth.GetFingerprintMaskingScript()
	page.MustEvalOnNewDocument(script)
	return nil
}