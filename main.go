package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item string

func (i item) FilterValue() string { return string(i) }
func (i item) Title() string       { return string(i) }
func (i item) Description() string  { return "" }

type model struct {
	list     list.Model
	choice   string
	quitting bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			i, ok := m.list.SelectedItem().(item)
			if ok {
				m.choice = string(i)
				m.quitting = true
				return m, tea.Quit
			}
		}
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.choice != "" {
		return ""
	}
	if m.quitting {
		return ""
	}
	return docStyle.Render(m.list.View())
}

func getCSVAndExcelFiles() []string {
	var files []string

	// We're now working in the current directory (which was changed to exec dir in main)
	entries, err := os.ReadDir(".")
	if err != nil {
		return files
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".csv" || ext == ".xls" || ext == ".xlsx" {
			files = append(files, entry.Name())
		}
	}
	return files
}

func selectFile(files []string) (string, error) {
	items := make([]list.Item, len(files))
	for i, file := range files {
		items[i] = item(file)
	}

	const defaultWidth = 60
	const listHeight = 14

	delegate := list.NewDefaultDelegate()
	delegate.SetSpacing(0)

	l := list.New(items, delegate, defaultWidth, listHeight)
	l.Title = "Select a CSV or Excel file to process"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(true)

	m := model{list: l}

	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return "", err
	}

	finalModel := result.(model)
	if finalModel.choice == "" {
		return "", fmt.Errorf("no file selected")
	}

	return finalModel.choice, nil
}

func processFile(filename string) error {
	fmt.Printf("\n📋 Processing file: %s\n", filename)

	// Initialize components
	// When called from interactive mode, we're already in the right directory
	// When called from command line, use the path as provided
	fh := NewFileHandler(filename)
	scraper := NewScraper()
	analyzer := NewAnalyzer()

	// Read the file
	data, err := fh.Read()
	if err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	if len(data) == 0 {
		return fmt.Errorf("file is empty")
	}

	fmt.Printf("Found %d rows to process\n\n", len(data))

	// Process each row
	for i, row := range data {
		if len(row) == 0 {
			continue
		}

		domain := strings.TrimSpace(row[0])
		if domain == "" || strings.HasPrefix(strings.ToLower(domain), "domain") {
			// Skip header or empty domains
			continue
		}

		fmt.Printf("[%d/%d] Checking %s...\n", i+1, len(data), domain)

		// Fetch the website
		doc, err := scraper.FetchWebsite(domain)
		if err != nil {
			fmt.Printf("  ❌ Error fetching website: %v\n", err)
			// Ensure row has at least 2 columns
			for len(row) < 2 {
				row = append(row, "")
			}
			row[1] = "Error: Could not access website"
			data[i] = row
			continue
		}

		// Analyze the main page
		result := analyzer.Analyze(doc)

		// Try to find and analyze pricing page
		pricingURL := scraper.FindPricingPage(doc, domain)
		if pricingURL != "" {
			fmt.Printf("  📄 Found pricing page: %s\n", pricingURL)
			pricingDoc, err := scraper.FetchWebsite(pricingURL)
			if err == nil {
				pricingResult := analyzer.Analyze(pricingDoc)
				// Merge results
				if pricingResult.IsSubscription {
					result.IsSubscription = true
				}
				result.Prices = append(result.Prices, pricingResult.Prices...)
			}
		}

		// If no subscription detected, try with headless browser (for JavaScript-heavy sites)
		if !result.IsSubscription {
			fmt.Printf("  🌐 Retrying with headless browser for JavaScript content...\n")
			headlessDoc, err := scraper.FetchWebsiteWithHeadlessBrowser(domain)
			if err == nil {
				headlessResult := analyzer.Analyze(headlessDoc)

				// If headless browser found subscription indicators, use those results
				if headlessResult.IsSubscription {
					result.IsSubscription = true
					result.Prices = append(result.Prices, headlessResult.Prices...)
					fmt.Printf("  ✨ Detected via headless browser!\n")
				}

				// Also try pricing page with headless browser if found
				if !result.IsSubscription {
					headlessPricingURL := scraper.FindPricingPage(headlessDoc, domain)
					if headlessPricingURL != "" && headlessPricingURL != pricingURL {
						fmt.Printf("  📄 Found pricing page via headless: %s\n", headlessPricingURL)
						headlessPricingDoc, err := scraper.FetchWebsiteWithHeadlessBrowser(headlessPricingURL)
						if err == nil {
							headlessPricingResult := analyzer.Analyze(headlessPricingDoc)
							if headlessPricingResult.IsSubscription {
								result.IsSubscription = true
								result.Prices = append(result.Prices, headlessPricingResult.Prices...)
								fmt.Printf("  ✨ Detected via headless browser pricing page!\n")
							}
						}
					}
				}
			} else {
				fmt.Printf("  ⚠️  Headless browser error: %v\n", err)
			}
		}

		// Deduplicate prices
		priceMap := make(map[string]bool)
		uniquePrices := []string{}
		for _, price := range result.Prices {
			if !priceMap[price] {
				priceMap[price] = true
				uniquePrices = append(uniquePrices, price)
			}
		}
		result.Prices = uniquePrices

		// Update the row
		for len(row) < 2 {
			row = append(row, "")
		}

		if result.IsSubscription {
			row[1] = "Yes - Subscription Model"
			fmt.Printf("  ✅ Subscription model detected\n")
		} else {
			row[1] = "No - Not a subscription"
			fmt.Printf("  ⚪ No subscription model detected\n")
		}

		// Add prices to columns 3+
		if len(result.Prices) > 0 {
			fmt.Printf("  💰 Prices found: %s\n", strings.Join(result.Prices, ", "))
			// Ensure we have enough columns
			for len(row) < 2+len(result.Prices) {
				row = append(row, "")
			}
			for j, price := range result.Prices {
				row[2+j] = price
			}
		}

		data[i] = row
		fmt.Println()
	}

	// Write the updated data back to file
	fmt.Printf("💾 Saving results to %s...\n", filename)
	if err := fh.Write(data); err != nil {
		return fmt.Errorf("error writing file: %v", err)
	}

	fmt.Println("✨ Processing complete!")
	return nil
}

func main() {
	fmt.Println("🔍 Subscription Identifier")
	fmt.Println("==========================")
	fmt.Println()

	// Change to executable's directory if running without arguments
	if len(os.Args) <= 1 {
		execPath, err := os.Executable()
		if err == nil {
			execDir := filepath.Dir(execPath)
			os.Chdir(execDir)
			fmt.Printf("Looking for files in: %s\n\n", execDir)
		}
	}

	var selectedFile string

	// Check if file was provided as command-line argument
	if len(os.Args) > 1 {
		selectedFile = os.Args[1]
		fmt.Printf("Processing file from command-line: %s\n", selectedFile)
	} else {
		// Get list of CSV and Excel files
		files := getCSVAndExcelFiles()
		if len(files) == 0 {
			fmt.Println("❌ No CSV or Excel files found in application directory")
			fmt.Println("\nPress Enter to exit...")
			fmt.Scanln()
			os.Exit(1)
		}

		// Let user select a file
		var err error
		selectedFile, err = selectFile(files)
		if err != nil {
			log.Fatal(err)
		}
	}

	// Process the selected file
	if err := processFile(selectedFile); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		if len(os.Args) <= 1 {
			fmt.Println("\nPress Enter to exit...")
			fmt.Scanln()
		}
		os.Exit(1)
	}

	if len(os.Args) <= 1 {
		fmt.Println("\nPress Enter to exit...")
		fmt.Scanln()
	}
}