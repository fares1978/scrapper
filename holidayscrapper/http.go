package holidayscrapper

import (
	"fmt"
	"io"
	"strings"

	"github.com/go-resty/resty/v2"
)

// TODO: move later to the microservice itself
// func GetHolidayProducts(customerID, password string, restyClient *resty.Client) ([]Product, error) {
// 	apiURL := fmt.Sprintf("https://www.holidayproducts.com/cfapi/webservices/Stock-Levels.cfm?UN=%s&Pass=%s", customerID, password)

// 	resp, err := restyClient.R().
// 		SetHeader("Accept", "application/xml").
// 		Get(apiURL)

// 	if err != nil {
// 		return nil, fmt.Errorf("request failed: %w", err)
// 	}

// 	if resp.StatusCode() != 200 {
// 		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode(), resp.Status())
// 	}
// 	var result Result
// 	restyClient.R().SetResult(&result).Get(apiURL)

// 	return result.Products, nil
// }

func FetchProductImages(customerID, password, upc string, holidayClient *resty.Client) ([]ProductImage, error) {
	// === Step 1: Login ===
	loginURL := "https://www.holidayproducts.com/index.cfm"
	payload := fmt.Sprintf("GoingTo=/index.cfm?&LoginUsername=%s&LoginPassword=%s", customerID, password)

	loginResp, err := holidayClient.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(payload).
		Post(loginURL)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}
	if loginResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("login unsuccessful: HTTP %d", loginResp.StatusCode())
	}

	// === Step 2: Search by UPC ===
	surl := "https://www.holidayproducts.com/products-display.cfm?SearchTerms=%s"
	searchURL := fmt.Sprintf(surl, upc)
	searchResp, err := holidayClient.R().Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	if searchResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("search returned HTTP %d", searchResp.StatusCode())
	}

	// === Step 3: Extract PID ===
	pid := extractPID(searchResp.String())
	if pid == "" {
		return nil, fmt.Errorf("failed to extract PID for UPC: %s", upc)
	}

	// === Step 4: Fetch product details ===
	detailsUrl := "https://www.holidayproducts.com/product-detail.cfm?PID=%s"
	productDetailsURL := fmt.Sprintf(detailsUrl, pid)
	detailsResp, err := holidayClient.R().Get(productDetailsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch product details: %w", err)
	}
	if detailsResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("product details page returned HTTP %d", detailsResp.StatusCode())
	}

	// === Step 5: Parse ===
	bodyReader := io.NopCloser(strings.NewReader(detailsResp.String()))
	images, err := parseHolidayProductImages(bodyReader)
	if err != nil {
		return nil, fmt.Errorf("parsing failed: %w", err)
	}

	return images, nil
}
