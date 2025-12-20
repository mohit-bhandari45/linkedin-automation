package stealth

import (
	"math/rand"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36",
}

var timezones = []string{
	"America/New_York",
	"America/Los_Angeles",
	"America/Chicago",
	"Europe/London",
	"Europe/Paris",
	"Asia/Tokyo",
	"Asia/Shanghai",
}

var languages = []string{
	"en-US",
	"en-GB",
	"en-CA",
	"fr-FR",
	"de-DE",
	"es-ES",
}

func RandomUserAgent() string {
	return userAgents[rand.Intn(len(userAgents))]
}

func RandomTimezone() string {
	return timezones[rand.Intn(len(timezones))]
}

func RandomLanguage() string {
	return languages[rand.Intn(len(languages))]
}

// GetFingerprintMaskingScript returns JavaScript to mask browser fingerprint
func GetFingerprintMaskingScript() string {
	return `
		// Mask webdriver
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});

		// Override plugins
		Object.defineProperty(navigator, 'plugins', {
			get: () => [1, 2, 3, 4, 5]
		});

		// Override languages
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-US', 'en']
		});

		// Mask chrome runtime
		window.chrome = {
			runtime: {}
		};

		// Override permissions
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);

		// Canvas fingerprint masking
		const getContext = HTMLCanvasElement.prototype.getContext;
		HTMLCanvasElement.prototype.getContext = function(type) {
			if (type === '2d' || type === 'webgl') {
				const context = getContext.apply(this, arguments);
				const originalGetImageData = context.getImageData;
				context.getImageData = function() {
					const imageData = originalGetImageData.apply(this, arguments);
					for (let i = 0; i < imageData.data.length; i += 4) {
						imageData.data[i] += Math.floor(Math.random() * 10) - 5;
					}
					return imageData;
				};
				return context;
			}
			return getContext.apply(this, arguments);
		};

		// WebGL fingerprint masking
		const getParameter = WebGLRenderingContext.prototype.getParameter;
		WebGLRenderingContext.prototype.getParameter = function(parameter) {
			if (parameter === 37445) {
				return 'Intel Inc.';
			}
			if (parameter === 37446) {
				return 'Intel Iris OpenGL Engine';
			}
			return getParameter.apply(this, arguments);
		};
	`
}

func RandomViewport() (int, int) {
	viewports := [][]int{
		{1920, 1080},
		{1366, 768},
		{1536, 864},
		{1440, 900},
		{1280, 720},
	}
	idx := rand.Intn(len(viewports))
	return viewports[idx][0], viewports[idx][1]
}
