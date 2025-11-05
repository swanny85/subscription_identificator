package main

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type AnalysisResult struct {
	IsSubscription bool
	IsLeadGen      bool
	BusinessType   string
	Prices         []string
}

type Analyzer struct {
	subscriptionKeywords []string
	planTierKeywords     []string
	freeTrialKeywords    []string
	upgradeKeywords      []string
	saasKeywords         []string
	paymentTerms         []string
	pricingPageKeywords  []string
	pricePatterns        []*regexp.Regexp
	// Lead Gen keywords
	leadGenCoreKeywords        []string
	leadGenB2BKeywords         []string
	leadGenAppointmentKeywords []string
	leadGenOutreachKeywords    []string
	leadGenServiceKeywords     []string
	// Business Type keywords
	agencyKeywords     []string
	consultingKeywords []string
	saasTypeKeywords   []string
	ecommerceKeywords  []string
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
		planTierKeywords: []string{
			"pro plan", "premium plan", "enterprise plan",
			"team plan", "agency plan", "business plan",
			"starter plan", "professional plan", "basic plan",
			"free plan", "advanced plan",
		},
		freeTrialKeywords: []string{
			"try free", "start your free", "free trial",
			"no credit card required", "risk-free",
			"day trial", "days free", "trial period",
		},
		upgradeKeywords: []string{
			"upgrade", "upgrade your plan", "upgrade to",
			"premium version", "premium features",
			"requires pro", "requires premium", "requires enterprise",
			"available on pro", "available on premium",
		},
		saasKeywords: []string{
			"api access", "sdk", "integrations", "webhooks",
			"workspace", "team members", "collaborate",
			"sso", "single sign-on", "dashboard",
			"book a demo", "request demo",
			"sign up", "sign in", "create account", "get started",
			"start free", "try for free", "start trial",
			"login", "log in", "register now",
		},
		paymentTerms: []string{
			"cancel anytime", "no commitment",
			"lifetime access", "pay once", "one-time payment",
			"billed monthly", "billed annually", "billed yearly",
		},
		pricingPageKeywords: []string{
			"/pricing", "/plans", "/subscribe",
			"see pricing", "view plans", "compare plans",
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
		// Lead Gen keywords
		leadGenCoreKeywords: []string{
			"lead generation", "lead gen", "b2b lead gen", "b2b lead generation",
			"appointment setting", "appointment setter", "cold email", "cold emailing",
			"cold outreach", "outreach services", "outbound sales",
			"sales outreach", "email outreach", "lead generation services",
		},
		leadGenB2BKeywords: []string{
			"sales development", "sdr services", "sdr outsourcing",
			"bdr services", "bdr outsourcing", "business development representative",
			"sales development representative", "prospecting services",
			"lead qualification", "sales qualified leads", "sql generation",
			"mql generation", "marketing qualified leads",
		},
		leadGenAppointmentKeywords: []string{
			"book appointments", "schedule appointments", "fill your calendar",
			"calendar filling", "meeting booking", "demo booking",
			"sales meetings", "qualified appointments", "appointment generation",
		},
		leadGenOutreachKeywords: []string{
			"cold calling", "cold call", "email campaigns", "outbound campaigns",
			"multichannel outreach", "linkedin outreach", "social selling",
			"outbound lead generation", "outbound prospecting",
		},
		leadGenServiceKeywords: []string{
			"our services", "what we do", "services we offer",
			"we help", "we generate", "we book", "we set",
			"pipeline generation", "sales pipeline", "qualified leads",
			"we specialize in", "we provide",
		},
		// Business Type keywords
		agencyKeywords: []string{
			"marketing agency", "creative agency", "advertising agency",
			"brand agency", "digital agency", "media agency",
			"full-service agency", "branding agency", "design agency",
		},
		consultingKeywords: []string{
			"consulting", "consultant", "consultants", "advisory",
			"strategy consulting", "management consulting", "business consulting",
			"strategic advisor", "consulting firm", "consulting services",
		},
		saasTypeKeywords: []string{
			"software", "platform", "saas", "cloud-based",
			"web app", "application", "tool", "solution",
			"software platform", "cloud platform",
		},
		ecommerceKeywords: []string{
			"shop", "store", "buy online", "e-commerce", "ecommerce",
			"online store", "add to cart", "shopping cart",
			"buy now", "purchase", "products for sale",
		},
	}
}

func (a *Analyzer) Analyze(doc *goquery.Document) AnalysisResult {
	result := AnalysisResult{
		IsSubscription: false,
		IsLeadGen:      false,
		BusinessType:   "",
		Prices:         []string{},
	}

	// Look for pricing tables or cards first (most reliable)
	a.extractPricingCards(doc, &result)

	// If we didn't find pricing sections, do a broader search
	// but with exclusions for testimonials
	if len(result.Prices) == 0 {
		priceMap := make(map[string]bool)
		doc.Find("*").Each(func(i int, sel *goquery.Selection) {
			// Skip excluded sections (testimonials, case studies, etc.)
			if a.isExcludedSection(sel) {
				return
			}

			text := sel.Text()
			for _, pattern := range a.pricePatterns {
				matches := pattern.FindAllString(text, -1)
				for _, match := range matches {
					match = strings.TrimSpace(match)
					if match != "" && !priceMap[match] {
						// Validate this price isn't in a testimonial context
						if !a.isTestimonialPrice(match, sel) {
							priceMap[match] = true
							result.Prices = append(result.Prices, match)
						}
					}
				}
			}
		})
	}

	// Use scoring system to detect subscription model
	subscriptionScore := a.calculateSubscriptionScore(doc)

	// Mark as subscription if score is high enough
	// Score >= 2: Strong indicators present (e.g., plan tiers + free trial)
	// Score >= 1 AND prices found: Moderate indicators with pricing
	if subscriptionScore >= 2 || (subscriptionScore >= 1 && len(result.Prices) > 0) {
		result.IsSubscription = true
	}

	// Use scoring system to detect lead gen service
	leadGenScore := a.calculateLeadGenScore(doc)

	// Mark as lead gen if score is high enough
	// Score >= 2: Strong indicators present
	if leadGenScore >= 2 {
		result.IsLeadGen = true
	}

	// Detect business type
	result.BusinessType = a.detectBusinessType(doc, result.IsLeadGen, result.IsSubscription)

	// Limit prices to the most relevant ones
	if len(result.Prices) > 5 {
		result.Prices = result.Prices[:5]
	}

	return result
}

// calculateSubscriptionScore assigns points for various subscription indicators
func (a *Analyzer) calculateSubscriptionScore(doc *goquery.Document) int {
	score := 0
	bodyText := strings.ToLower(doc.Find("body").Text())

	// Check for traditional subscription keywords (1 point)
	for _, keyword := range a.subscriptionKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for plan tier keywords (1 point)
	for _, keyword := range a.planTierKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for free trial language (1 point)
	for _, keyword := range a.freeTrialKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for upgrade/premium language (1 point)
	for _, keyword := range a.upgradeKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for SaaS indicators (1 point)
	for _, keyword := range a.saasKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for payment terms (1 point)
	for _, keyword := range a.paymentTerms {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for pricing page links (2 points - strong indicator)
	pricingLinkFound := false
	doc.Find("a").Each(func(i int, sel *goquery.Selection) {
		href, _ := sel.Attr("href")
		linkText := strings.ToLower(sel.Text())
		href = strings.ToLower(href)

		for _, keyword := range a.pricingPageKeywords {
			if strings.Contains(linkText, keyword) || strings.Contains(href, keyword) {
				pricingLinkFound = true
				return
			}
		}
	})
	if pricingLinkFound {
		score += 2 // Pricing page link is a very strong indicator
	}

	return score
}

// calculateLeadGenScore assigns points for lead generation service indicators
func (a *Analyzer) calculateLeadGenScore(doc *goquery.Document) int {
	score := 0
	bodyText := strings.ToLower(doc.Find("body").Text())

	// Check for core lead gen keywords (1 point)
	for _, keyword := range a.leadGenCoreKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for B2B/sales development keywords (1 point)
	for _, keyword := range a.leadGenB2BKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for appointment keywords (1 point)
	for _, keyword := range a.leadGenAppointmentKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for outreach keywords (1 point)
	for _, keyword := range a.leadGenOutreachKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	// Check for service page indicators (1 point)
	for _, keyword := range a.leadGenServiceKeywords {
		if strings.Contains(bodyText, keyword) {
			score++
			break
		}
	}

	return score
}

// detectBusinessType determines the primary business type
func (a *Analyzer) detectBusinessType(doc *goquery.Document, isLeadGen bool, isSubscription bool) string {
	bodyText := strings.ToLower(doc.Find("body").Text())

	// Priority 1: Lead Gen Service
	if isLeadGen {
		return "Lead Gen Service"
	}

	// Priority 2: SaaS/Software
	if isSubscription {
		for _, keyword := range a.saasTypeKeywords {
			if strings.Contains(bodyText, keyword) {
				return "SaaS/Software"
			}
		}
	}

	// Priority 3: Marketing/Agency
	for _, keyword := range a.agencyKeywords {
		if strings.Contains(bodyText, keyword) {
			return "Marketing/Agency"
		}
	}

	// Priority 4: Consulting
	for _, keyword := range a.consultingKeywords {
		if strings.Contains(bodyText, keyword) {
			return "Consulting"
		}
	}

	// Priority 5: E-commerce
	for _, keyword := range a.ecommerceKeywords {
		if strings.Contains(bodyText, keyword) {
			return "E-commerce"
		}
	}

	// Default: Other
	return "Other"
}

func (a *Analyzer) isExcludedSection(sel *goquery.Selection) bool {
	// Check if element or its parents are testimonial/case study sections
	excludedKeywords := []string{
		"testimonial", "review", "case-study", "case study", "casestudy",
		"success-story", "success story", "customer-story", "customer story",
		"portfolio", "showcase",
	}

	// Check element's own class and id
	class, _ := sel.Attr("class")
	id, _ := sel.Attr("id")
	classAndID := strings.ToLower(class + " " + id)

	for _, keyword := range excludedKeywords {
		if strings.Contains(classAndID, keyword) {
			return true
		}
	}

	// Check parents up to 3 levels
	parent := sel.Parent()
	for i := 0; i < 3 && parent != nil && parent.Length() > 0; i++ {
		class, _ := parent.Attr("class")
		id, _ := parent.Attr("id")
		parentClassAndID := strings.ToLower(class + " " + id)

		for _, keyword := range excludedKeywords {
			if strings.Contains(parentClassAndID, keyword) {
				return true
			}
		}
		parent = parent.Parent()
	}

	return false
}

func (a *Analyzer) isTestimonialPrice(price string, sel *goquery.Selection) bool {
	// Check if this price appears in a testimonial/revenue context
	testimonialKeywords := []string{
		"revenue", "arr", "mrr", "raised", "funded", "funding",
		"valuation", "earned", "made", "achieved", "grew to",
		"scaled to", "built to", "reached",
	}

	// Get surrounding context (element's text and parent's text)
	text := strings.ToLower(sel.Text())
	parent := sel.Parent()
	if parent != nil && parent.Length() > 0 {
		text += " " + strings.ToLower(parent.Text())
	}

	// Check for testimonial keywords near the price
	for _, keyword := range testimonialKeywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}

	// Check for large number patterns that suggest business metrics
	// $10M, $3M, $40k, etc.
	if strings.Contains(price, "M") || strings.Contains(price, "B") || strings.Contains(price, "K") ||
		strings.Contains(price, "m") || strings.Contains(price, "b") || strings.Contains(price, "k") {
		return true
	}

	// Check for very large dollar amounts (likely business metrics, not subscription prices)
	// Extract the numeric part
	numStr := strings.TrimPrefix(price, "$")
	numStr = strings.TrimPrefix(numStr, "€")
	numStr = strings.TrimPrefix(numStr, "£")
	numStr = strings.Split(numStr, " ")[0] // Take first part before any text
	numStr = strings.Split(numStr, "/")[0] // Remove /mo, etc.

	// If it's just digits, check if it's unreasonably large for a subscription
	if len(numStr) > 0 {
		// Very rough check: if the string representation is > 4 digits without decimals,
		// it's likely $10000+ which is unusual for most subscriptions
		// This catches things like $1100, $10000 that might be one-time purchases
		parts := strings.Split(numStr, ".")
		if len(parts[0]) >= 5 { // $10000 or more
			return true
		}
	}

	return false
}

func (a *Analyzer) extractPricingCards(doc *goquery.Document, result *AnalysisResult) {
	// Look for common pricing card patterns
	selectors := []string{
		".pricing-card", ".price-card", ".plan-card",
		".pricing-box", ".price-box", ".plan-box",
		".pricing-table", ".price-table",
		"[class*='pricing']", "[class*='price']",
		"[class*='plan']", "[class*='tier']",
		"[id*='pricing']", "[id*='price']",
		"[id*='plan']", "[id*='tier']",
	}

	priceMap := make(map[string]bool)
	for _, selector := range selectors {
		doc.Find(selector).Each(func(i int, sel *goquery.Selection) {
			// Skip if this is actually an excluded section
			if a.isExcludedSection(sel) {
				return
			}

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
					if match != "" && !priceMap[match] {
						// Validate this price isn't in a testimonial context
						if !a.isTestimonialPrice(match, sel) {
							priceMap[match] = true
							result.Prices = append(result.Prices, match)
						}
					}
				}
			}
		})
	}
}