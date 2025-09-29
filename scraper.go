package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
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

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		// Try with https if http failed
		if strings.HasPrefix(url, "http://") {
			url = strings.Replace(url, "http://", "https://", 1)
			req, _ = http.NewRequestWithContext(context.Background(), "GET", url, nil)
			req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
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