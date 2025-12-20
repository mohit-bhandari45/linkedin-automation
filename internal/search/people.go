package search

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-rod/rod"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
)

type Criteria struct {
	Keywords string
	JobTitle string
	Company  string
	Location string
	MaxPages int
}

type Profile struct {
	Name     string
	URL      string
	Headline string
	Location string
}

func FindProfiles(page *rod.Page, criteria Criteria) ([]Profile, error) {
	var results []Profile
	seenURLs := make(map[string]bool)

	for pageNum := 1; pageNum <= criteria.MaxPages; pageNum++ {
		searchURL := buildSearchURL(criteria, pageNum)

		page.MustNavigate(searchURL)
		page.MustWaitLoad()
		stealth.HumanPause(2000, 3000)

		// Scroll to load more results
		stealth.ScrollHuman(page)
		stealth.HumanPause(2000, 3000)

		// Wait a bit more for results to load
		stealth.HumanPause(1000, 2000)

		// Find profile cards - LinkedIn search results
		// Multiple selectors for robustness (updated for current LinkedIn UI)
		selectors := []string{
			"div.entity-result__item",
			"li.reusable-search__result-container",
			"div.search-result__wrapper",
			"li[data-chameleon-result-urn]",
			"div.search-result",
			"li.search-result",
			"div[data-chameleon-result-urn]",
		}

		var elements rod.Elements
		var err error
		for _, selector := range selectors {
			elements, err = page.Elements(selector)
			if err == nil && len(elements) > 0 {
				break
			}
		}

		// If still no elements, try finding any links to /in/ profiles
		if len(elements) == 0 {
			// Try to find profile links directly (more generic approach)
			allLinks, err := page.Elements("a[href*='/in/']")
			if err == nil && len(allLinks) > 0 {
				// Filter out non-profile links (like /in/feed, /in/mynetwork, etc.)
				var profileLinks rod.Elements
				for _, link := range allLinks {
					href, err := link.Attribute("href")
					if err == nil && href != nil {
						urlStr := *href
						// Skip common non-profile links
						if !strings.Contains(urlStr, "/feed") &&
							!strings.Contains(urlStr, "/mynetwork") &&
							!strings.Contains(urlStr, "/jobs") &&
							!strings.Contains(urlStr, "/messaging") {
							profileLinks = append(profileLinks, link)
						}
					}
				}
				if len(profileLinks) > 0 {
					elements = profileLinks
				} else {
					break // No more results
				}
			} else {
				break // No more results
			}
		}

		for _, element := range elements {
			if len(results) >= 50 { // Limit total results
				break
			}

			// Extract profile URL - try multiple approaches
			var linkEl *rod.Element
			var href *string
			var err error

			// Try to find link in the element
			linkEl, err = element.Element("a.app-aware-link")
			if err != nil {
				linkEl, err = element.Element("a[href*='/in/']")
			}
			if err != nil {
				// If element itself is a link, use it
				if element.MustMatches("a[href*='/in/']") {
					linkEl = element
				} else {
					continue
				}
			}

			href, err = linkEl.Attribute("href")
			if err != nil || href == nil {
				continue
			}

			profileURL := normalizeProfileURL(*href)
			if profileURL == "" {
				continue
			}

			// Skip duplicates
			if seenURLs[profileURL] {
				continue
			}
			seenURLs[profileURL] = true

			// Extract name
			nameEl, err := element.Element("span.entity-result__title-text a, span.actor-name-with-distance")
			if err != nil {
				nameEl, err = element.Element("a[href*='/in/'] span")
			}
			name := ""
			if err == nil {
				name = strings.TrimSpace(nameEl.MustText())
			}

			// Extract headline
			headlineEl, err := element.Element("div.entity-result__primary-subtitle, div.search-result__snippets")
			headline := ""
			if err == nil {
				headline = strings.TrimSpace(headlineEl.MustText())
			}

			// Extract location
			locationEl, err := element.Element("div.entity-result__secondary-subtitle, div.search-result__location")
			location := ""
			if err == nil {
				location = strings.TrimSpace(locationEl.MustText())
			}

			results = append(results, Profile{
				Name:     name,
				URL:      profileURL,
				Headline: headline,
				Location: location,
			})
		}

		// Check if there's a next page
		nextPage, err := page.Element("button[aria-label='Next']")
		if err != nil || nextPage == nil {
			break // No more pages
		}

		stealth.HumanPause(2000, 4000)
	}

	return results, nil
}

func buildSearchURL(criteria Criteria, pageNum int) string {
	baseURL := "https://www.linkedin.com/search/results/people/"

	params := url.Values{}

	if criteria.Keywords != "" {
		params.Add("keywords", criteria.Keywords)
	}
	if criteria.JobTitle != "" {
		params.Add("title", criteria.JobTitle)
	}
	if criteria.Company != "" {
		params.Add("currentCompany", criteria.Company)
	}
	if criteria.Location != "" {
		params.Add("geoUrn", criteria.Location)
	}

	if pageNum > 1 {
		params.Add("page", fmt.Sprintf("%d", pageNum))
	}

	if len(params) > 0 {
		return baseURL + "?" + params.Encode()
	}
	return baseURL
}

func normalizeProfileURL(href string) string {
	// Handle relative URLs
	if strings.HasPrefix(href, "/") {
		href = "https://www.linkedin.com" + href
	}

	// Extract profile URL from LinkedIn URLs
	// LinkedIn URLs can be: /in/username, /in/username/, /in/username?trk=...
	if strings.Contains(href, "/in/") {
		parts := strings.Split(href, "/in/")
		if len(parts) > 1 {
			profilePart := strings.Split(parts[1], "?")[0]
			profilePart = strings.Split(profilePart, "/")[0]
			if profilePart != "" {
				return fmt.Sprintf("https://www.linkedin.com/in/%s", profilePart)
			}
		}
	}

	return ""
}
