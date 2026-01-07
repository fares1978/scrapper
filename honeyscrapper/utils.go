package honeyscrapper

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func extractWeight(s string) (float64, error) {
	// Match a decimal number at the start of the string (including optional +, -, digits, .)
	re := regexp.MustCompile(`^(\d+\.?\d*|\.\d+)`)
	match := re.FindString(s)
	if match == "" {
		return 0, fmt.Errorf("no numeric weight found in: %s", s)
	}
	return strconv.ParseFloat(match, 64)
}

func nextValue(label *goquery.Selection) string {
	next := label.Next()
	for next.Length() > 0 {
		if next.HasClass("value") {
			return strings.TrimSpace(next.Text())
		}
		next = next.Next()
	}
	return ""
}

func parsePrices(priceStr string) (float64, error) {
	// Remove any leading/trailing whitespace
	priceStr = strings.TrimSpace(priceStr)

	// Remove the dollar sign (and any other currency symbols if needed)
	// This handles cases like "$12.99", " $12.99", etc.
	cleaned := strings.TrimLeft(priceStr, "$\u00A0 ") // also trims non-breaking space & regular space

	if cleaned == "" {
		return 0, nil // No price available
	}

	// Parse to float64
	return strconv.ParseFloat(cleaned, 64)
}

func parseStock(stockStr string) (int, error) {
	// Split by whitespace and take the first token
	parts := strings.Fields(stockStr)
	if len(parts) == 0 {
		return 0, fmt.Errorf("empty stock string")
	}
	return strconv.Atoi(parts[0])
}
