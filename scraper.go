package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

type Scraper struct {
	client *http.Client
}

func NewScraper() *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *Scraper) FetchWebsite(domain string) (*goquery.Document, error) {
	url := s.normalizeURL(domain)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := s.client.Do(req)
	if err != nil {
		// Try with https if http failed
		if strings.HasPrefix(url, "http://") {
			url = strings.Replace(url, "http://", "https://", 1)
			req, _ = http.NewRequestWithContext(context.Background(), "GET", url, nil)
			req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
			resp, err = s.client.Do(req)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	return goquery.NewDocumentFromReader(resp.Body)
}

func (s *Scraper) FindPricingPage(doc *goquery.Document, baseURL string) string {
	pricingKeywords := []string{"pricing", "plans", "subscribe", "subscription", "price", "cost", "buy"}

	var pricingURL string

	doc.Find("a").Each(func(i int, sel *goquery.Selection) {
		href, exists := sel.Attr("href")
		if !exists {
			return
		}

		linkText := strings.ToLower(sel.Text())
		href = strings.ToLower(href)

		for _, keyword := range pricingKeywords {
			if strings.Contains(linkText, keyword) || strings.Contains(href, keyword) {
				pricingURL = s.resolveURL(href, baseURL)
				return
			}
		}
	})

	return pricingURL
}

func (s *Scraper) normalizeURL(domain string) string {
	domain = strings.TrimSpace(domain)

	if !strings.HasPrefix(domain, "http://") && !strings.HasPrefix(domain, "https://") {
		domain = "https://" + domain
	}

	return domain
}

func (s *Scraper) resolveURL(href, baseURL string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}

	if strings.HasPrefix(href, "/") {
		baseURL = strings.TrimSuffix(baseURL, "/")
		return baseURL + href
	}

	return baseURL + "/" + href
}

// FetchWebsiteWithHeadlessBrowser uses chromedp to fetch a website and render JavaScript
func (s *Scraper) FetchWebsiteWithHeadlessBrowser(domain string) (*goquery.Document, error) {
	url := s.normalizeURL(domain)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// Create allocator context for headless chrome
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
			chromedp.Flag("disable-blink-features", "AutomationControlled"),
			chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"),
		)...,
	)
	defer allocCancel()

	// Create chrome instance
	chromeCtx, chromeCancel := chromedp.NewContext(allocCtx)
	defer chromeCancel()

	// Navigate and wait for page to load
	var htmlContent string
	err := chromedp.Run(chromeCtx,
		chromedp.Navigate(url),
		// Wait for body to be present
		chromedp.WaitVisible("body", chromedp.ByQuery),
		// Wait a bit for JavaScript to execute
		chromedp.Sleep(3*time.Second),
		// Get the full HTML
		chromedp.OuterHTML("html", &htmlContent, chromedp.ByQuery),
	)

	if err != nil {
		return nil, fmt.Errorf("chromedp error: %w", err)
	}

	// Parse the HTML with goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return doc, nil
}