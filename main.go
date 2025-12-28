package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	subscribeURL := flag.String("url", "", "Surge subscription URL")
	outputFile := flag.String("output", "config/surge.conf", "Output config file path")
	rulesDir := flag.String("rules", ".", "Directory containing .rule files")
	polling := flag.Bool("polling", false, "Enable polling mode (refresh every 30 minutes)")
	flag.Parse()

	if *subscribeURL == "" {
		fmt.Println("Error: Please provide Surge subscription URL using -url flag")
		fmt.Println("Usage: surgerulemerge -url <subscription_url> [-output <output_path>] [-rules <rules_directory>] [-polling]")
		os.Exit(1)
	}

	fmt.Println("Surge Rule Merge Tool")
	fmt.Println("=====================")
	fmt.Printf("Subscription URL: %s\n", *subscribeURL)
	fmt.Printf("Rules Directory: %s\n", *rulesDir)
	fmt.Printf("Output File: %s\n", *outputFile)
	fmt.Printf("Polling Mode: %v\n\n", *polling)

	if *polling {
		// Run in polling mode
		runPolling(*subscribeURL, *outputFile, *rulesDir)
	} else {
		// Run once
		runOnce(*subscribeURL, *outputFile, *rulesDir)
	}
}

// runOnce executes the merge operation once
func runOnce(subscribeURL, outputFile, rulesDir string) {
	err := processMerge(subscribeURL, outputFile, rulesDir)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("\nDone!")
}

// runPolling executes the merge operation every 30 minutes
func runPolling(subscribeURL, outputFile, rulesDir string) {
	fmt.Println("Starting polling mode (will refresh every 30 minutes)")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	// Run immediately on start
	fmt.Printf("[%s] Starting initial merge...\n", time.Now().Format("2006-01-02 15:04:05"))
	err := processMerge(subscribeURL, outputFile, rulesDir)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("[%s] ✓ Merge completed successfully\n\n", time.Now().Format("2006-01-02 15:04:05"))
	}

	// Run on ticker
	for range ticker.C {
		fmt.Printf("[%s] Starting scheduled merge...\n", time.Now().Format("2006-01-02 15:04:05"))
		err := processMerge(subscribeURL, outputFile, rulesDir)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("[%s] ✓ Merge completed successfully\n\n", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
}

// processMerge performs the complete merge operation
func processMerge(subscribeURL, outputFile, rulesDir string) error {
	// Fetch Surge subscription config
	fmt.Println("Fetching Surge subscription...")
	config, err := fetchSubscription(subscribeURL)
	if err != nil {
		return fmt.Errorf("fetching subscription: %w", err)
	}
	fmt.Printf("✓ Successfully fetched config (%d bytes)\n\n", len(config))

	// Read all .rule files
	fmt.Println("Reading .rule files...")
	rules, err := readRuleFiles(rulesDir)
	if err != nil {
		return fmt.Errorf("reading rule files: %w", err)
	}
	fmt.Printf("✓ Found %d rules from .rule files\n\n", len(rules))

	// Merge rules into config
	fmt.Println("Merging rules into config...")
	mergedConfig := mergeRules(config, rules)
	fmt.Println("✓ Rules merged successfully\n")

	// Save to output file
	fmt.Printf("Saving to %s...\n", outputFile)
	err = saveConfig(outputFile, mergedConfig)
	if err != nil {
		return fmt.Errorf("saving config: %w", err)
	}
	fmt.Println("✓ Config saved successfully")

	return nil
}

// fetchSubscription downloads the Surge config from subscription URL
func fetchSubscription(url string) (string, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return string(body), nil
}

// readRuleFiles reads all .rule files in the specified directory
func readRuleFiles(dir string) ([]string, error) {
	var allRules []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || !strings.HasSuffix(path, ".rule") {
			return nil
		}

		fmt.Printf("  Reading: %s\n", path)
		rules, err := readRuleFile(path)
		if err != nil {
			return fmt.Errorf("error reading %s: %w", path, err)
		}

		allRules = append(allRules, rules...)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return allRules, nil
}

// readRuleFile reads a single .rule file and returns the rules
func readRuleFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var rules []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		rules = append(rules, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

// mergeRules merges the custom rules into the Surge config
func mergeRules(config string, customRules []string) string {
	lines := strings.Split(config, "\n")
	var result []string
	inRuleSection := false
	rulesInserted := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect [Rule] section
		if trimmed == "[Rule]" {
			inRuleSection = true
			result = append(result, line)

			// Insert custom rules right after [Rule] section header
			if !rulesInserted && len(customRules) > 0 {
				result = append(result, "# Custom Rules from .rule files")
				result = append(result, customRules...)
				result = append(result, "")
				rulesInserted = true
			}
			continue
		}

		// Detect when we leave the [Rule] section
		if inRuleSection && strings.HasPrefix(trimmed, "[") && trimmed != "[Rule]" {
			inRuleSection = false
		}

		result = append(result, line)
	}

	// If no [Rule] section found, create one
	if !rulesInserted && len(customRules) > 0 {
		result = append(result, "", "[Rule]")
		result = append(result, "# Custom Rules from .rule files")
		result = append(result, customRules...)
	}

	return strings.Join(result, "\n")
}

// saveConfig saves the merged config to a file
func saveConfig(filename string, content string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
