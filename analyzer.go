package main

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type AnalysisResult struct {
	IsSubscription bool
	Prices         []string
}

type Analyzer struct {
	subscriptionKeywords []string
	pricePatterns        []*regexp.Regexp
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		subscriptionKeywords: []string{
			"subscription", "subscribe", "monthly", "month",
			"yearly", "annual", "annually", "per month",
			"per year", "/mo", "/month", "/yr", "/year",
			"recurring", "billing", "membership", "plan",
			"tier", "package", "per user", "per seat",
			"free trial", "cancel anytime", "renew",
		},
		pricePatterns: []*regexp.Regexp{
			regexp.MustCompile(`\$\d+(?:\.\d{2})?(?:\s*(?:/|per)\s*(?:mo|month|yr|year|user|seat))?`),
			regexp.MustCompile(`€\d+(?:\.\d{2})?(?:\s*(?:/|per)\s*(?:mo|month|yr|year|user|seat))?`),
			regexp.MustCompile(`£\d+(?:\.\d{2})?(?:\s*(?:/|per)\s*(?:mo|month|yr|year|user|seat))?`),
			regexp.MustCompile(`USD\s*\d+(?:\.\d{2})?`),
			regexp.MustCompile(`EUR\s*\d+(?:\.\d{2})?`),
			regexp.MustCompile(`GBP\s*\d+(?:\.\d{2})?`),
			regexp.MustCompile(`\d+(?:\.\d{2})?\s*(?:USD|EUR|GBP|dollars?|euros?|pounds?)`),
		},
	}
}

func (a *Analyzer) Analyze(doc *goquery.Document) AnalysisResult {
	result := AnalysisResult{
		IsSubscription: false,
		Prices:         []string{},
	}

	bodyText := strings.ToLower(doc.Find("body").Text())

	// Check for subscription keywords
	for _, keyword := range a.subscriptionKeywords {
		if strings.Contains(bodyText, keyword) {
			result.IsSubscription = true
			break
		}
	}

	// Extract prices
	priceMap := make(map[string]bool)
	doc.Find("*").Each(func(i int, sel *goquery.Selection) {
		text := sel.Text()
		for _, pattern := range a.pricePatterns {
			matches := pattern.FindAllString(text, -1)
			for _, match := range matches {
				match = strings.TrimSpace(match)
				if match != "" && !priceMap[match] {
					priceMap[match] = true
					result.Prices = append(result.Prices, match)
				}
			}
		}
	})

	// Look for pricing tables or cards
	a.extractPricingCards(doc, &result)

	// Limit prices to the most relevant ones
	if len(result.Prices) > 5 {
		result.Prices = result.Prices[:5]
	}

	return result
}

func (a *Analyzer) extractPricingCards(doc *goquery.Document, result *AnalysisResult) {
	// Look for common pricing card patterns
	selectors := []string{
		".pricing-card", ".price-card", ".plan-card",
		".pricing-box", ".price-box", ".plan-box",
		".pricing-table", ".price-table",
		"[class*='pricing']", "[class*='price']",
		"[id*='pricing']", "[id*='price']",
	}

	for _, selector := range selectors {
		doc.Find(selector).Each(func(i int, sel *goquery.Selection) {
			text := sel.Text()

			// Check for subscription indicators in pricing cards
			textLower := strings.ToLower(text)
			for _, keyword := range a.subscriptionKeywords {
				if strings.Contains(textLower, keyword) {
					result.IsSubscription = true
					break
				}
			}

			// Extract prices from cards
			for _, pattern := range a.pricePatterns {
				matches := pattern.FindAllString(text, -1)
				for _, match := range matches {
					match = strings.TrimSpace(match)
					if match != "" {
						// Check if price already exists
						exists := false
						for _, existingPrice := range result.Prices {
							if existingPrice == match {
								exists = true
								break
							}
						}
						if !exists {
							result.Prices = append(result.Prices, match)
						}
					}
				}
			}
		})
	}
}