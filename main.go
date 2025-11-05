package main

import (
	"flag"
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

func selectDetectionMode() (int, error) {
	modes := []string{
		"Find Subscription-Based Services",
		"Find Lead Generation Services",
	}

	items := make([]list.Item, len(modes))
	for i, mode := range modes {
		items[i] = item(mode)
	}

	const defaultWidth = 60
	const listHeight = 8

	delegate := list.NewDefaultDelegate()
	delegate.SetSpacing(0)

	l := list.New(items, delegate, defaultWidth, listHeight)
	l.Title = "Select Detection Mode"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(true)

	m := model{list: l}

	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return 0, err
	}

	finalModel := result.(model)
	if finalModel.choice == "" {
		return 0, fmt.Errorf("no mode selected")
	}

	// Return 1 for subscription, 2 for lead gen
	for i, mode := range modes {
		if finalModel.choice == mode {
			return i + 1, nil
		}
	}

	return 0, fmt.Errorf("invalid mode selected")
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

func processFile(filename string, detectionMode int) error {
	// Display the selected mode
	if detectionMode == 1 {
		fmt.Printf("\n🔍 Mode: Subscription Detection\n")
	} else {
		fmt.Printf("\n🔍 Mode: Lead Generation Service Detection\n")
	}
	fmt.Printf("📋 Processing file: %s\n", filename)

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

	// Find the domain column index
	domainColIndex := -1
	if len(data) > 0 && len(data[0]) > 0 {
		for i, header := range data[0] {
			headerLower := strings.ToLower(strings.TrimSpace(header))
			if headerLower == "domain" || headerLower == "company domain" {
				domainColIndex = i
				fmt.Printf("Found domain column at index %d: %s\n\n", i, header)
				break
			}
		}
	}

	// If no header found, assume column 0 is domain
	if domainColIndex == -1 {
		domainColIndex = 0
		fmt.Printf("No domain column header found, using column 0\n\n")
	}

	// Process each row
	for i, row := range data {
		if len(row) == 0 {
			continue
		}

		// Handle header row - add new column headers
		if i == 0 {
			headerLower := strings.ToLower(strings.TrimSpace(row[domainColIndex]))
			if headerLower == "domain" || headerLower == "company domain" {
				// This is a header row, add new headers after domain column based on mode
				newRow := make([]string, 0, len(row)+3)
				newRow = append(newRow, row[:domainColIndex+1]...)

				if detectionMode == 1 {
					// Subscription mode: only add Subscription Status
					newRow = append(newRow, "Subscription Status")
				} else {
					// Lead Gen mode: add Lead Gen Status and Business Type
					newRow = append(newRow, "Lead Gen Status", "Business Type")
				}

				newRow = append(newRow, row[domainColIndex+1:]...)
				data[i] = newRow
				continue
			}
		}

		// Get domain from the correct column
		if len(row) <= domainColIndex {
			continue
		}
		domain := strings.TrimSpace(row[domainColIndex])
		if domain == "" {
			continue
		}

		fmt.Printf("[%d/%d] Checking %s...\n", i+1, len(data), domain)

		// Fetch the website
		doc, err := scraper.FetchWebsite(domain)
		if err != nil {
			fmt.Printf("  ❌ Error fetching website: %v\n", err)
			// Insert error columns after domain column based on mode
			newRow := make([]string, 0, len(row)+3)
			newRow = append(newRow, row[:domainColIndex+1]...)

			if detectionMode == 1 {
				// Subscription mode: only add error for subscription status
				newRow = append(newRow, "Error: Could not access website")
			} else {
				// Lead Gen mode: add error for both columns
				newRow = append(newRow, "Error: Could not access website", "")
			}

			if len(row) > domainColIndex+1 {
				newRow = append(newRow, row[domainColIndex+1:]...)
			}
			data[i] = newRow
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

		// Build new row with results inserted after domain column based on mode
		var newRow []string

		if detectionMode == 1 {
			// Subscription mode: only add subscription status and prices
			newRow = make([]string, 0, len(row)+1+len(result.Prices))

			// Add everything up to and including the domain column
			newRow = append(newRow, row[:domainColIndex+1]...)

			// Add subscription status
			if result.IsSubscription {
				newRow = append(newRow, "Yes")
				fmt.Printf("  ✅ Subscription model detected\n")
			} else {
				newRow = append(newRow, "No")
				fmt.Printf("  ⚪ No subscription model detected\n")
			}

			// Add prices
			if len(result.Prices) > 0 {
				fmt.Printf("  💰 Prices found: %s\n", strings.Join(result.Prices, ", "))
				newRow = append(newRow, result.Prices...)
			}
		} else {
			// Lead Gen mode: add lead gen status and business type
			newRow = make([]string, 0, len(row)+2)

			// Add everything up to and including the domain column
			newRow = append(newRow, row[:domainColIndex+1]...)

			// Add lead gen status
			if result.IsLeadGen {
				newRow = append(newRow, "Yes")
				fmt.Printf("  🎯 Lead Gen service detected\n")
			} else {
				newRow = append(newRow, "No")
				fmt.Printf("  ⚪ No lead gen service detected\n")
			}

			// Add business type
			newRow = append(newRow, result.BusinessType)
			fmt.Printf("  🏢 Business Type: %s\n", result.BusinessType)
		}

		// Add any remaining columns from original row
		if len(row) > domainColIndex+1 {
			newRow = append(newRow, row[domainColIndex+1:]...)
		}

		data[i] = newRow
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
	// Define command-line flags
	modeFlag := flag.Int("mode", 0, "Detection mode: 1 for Subscription, 2 for Lead Gen")
	flag.Parse()

	fmt.Println("🔍 Subscription Identifier")
	fmt.Println("==========================")
	fmt.Println()

	// Change to executable's directory if running without positional arguments
	args := flag.Args()
	if len(args) == 0 {
		execPath, err := os.Executable()
		if err == nil {
			execDir := filepath.Dir(execPath)
			os.Chdir(execDir)
			fmt.Printf("Looking for files in: %s\n\n", execDir)
		}
	}

	var selectedFile string
	var detectionMode int

	// Check if mode was provided via flag
	if *modeFlag > 0 {
		if *modeFlag != 1 && *modeFlag != 2 {
			fmt.Println("❌ Invalid mode. Use 1 for Subscription or 2 for Lead Gen")
			os.Exit(1)
		}
		detectionMode = *modeFlag
	}

	// Check if file was provided as command-line argument
	if len(args) > 0 {
		selectedFile = args[0]
		fmt.Printf("Processing file from command-line: %s\n", selectedFile)

		// If mode not set via flag, prompt for it
		if detectionMode == 0 {
			var err error
			detectionMode, err = selectDetectionMode()
			if err != nil {
				log.Fatal(err)
			}
		}
	} else {
		// Interactive mode: select detection mode first (if not set via flag)
		if detectionMode == 0 {
			var err error
			detectionMode, err = selectDetectionMode()
			if err != nil {
				log.Fatal(err)
			}
		}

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
	if err := processFile(selectedFile, detectionMode); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		if len(args) == 0 {
			fmt.Println("\nPress Enter to exit...")
			fmt.Scanln()
		}
		os.Exit(1)
	}

	if len(args) == 0 {
		fmt.Println("\nPress Enter to exit...")
		fmt.Scanln()
	}
}