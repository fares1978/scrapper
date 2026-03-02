package honeyscraper

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-resty/resty/v2"
)

func Login(email, password string) (*resty.Client, error) {
	loginURL := "https://www.honeysplace.com/login"
	client := resty.New()
	loginPage, _ := client.R().Get(loginURL)
	doc, _ := goquery.NewDocumentFromReader(bytes.NewReader(loginPage.Body()))
	csrf, _ := doc.Find("input[name=_token]").Attr("value")
	_, err := client.R().
		SetFormData(map[string]string{
			"email":    email,
			"password": password,
			"_token":   csrf,
		}).
		Post(loginURL)
	if err != nil {
		return nil, err
	}
	homePage, err := client.R().Get("https://www.honeysplace.com/home")
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(homePage.Body()), "Welcome!") {
		return client, nil
	}
	return nil, fmt.Errorf("login failed, check your credentials")
}

func GetProductData(searchURL string, client *resty.Client) (*ProductInfo, error) {
	productUrl, err := url.Parse(searchURL)
	if !strings.HasPrefix(productUrl.Host, "www.") {
		productUrl.Host = "www." + productUrl.Host
	}
	productPage, err := client.R().Get(productUrl.String())
	if err != nil {
		return nil, err
	}
	if productPage.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to fetch product page, status code: %d", productPage.StatusCode())
	}
	productDoc, _ := goquery.NewDocumentFromReader(bytes.NewReader(productPage.Body()))
	// title
	title := productDoc.Find("title").Text()
	// description
	var description string
	productDoc.Find(".section-header").Each(func(i int, s *goquery.Selection) {
		headerText := strings.TrimSpace(s.Text())
		if strings.Contains(headerText, "Description") {
			// Go to parent, then find section-body
			body := s.Parent().Find(".section-body").First()
			description = strings.TrimSpace(body.Text())
		}
	})
	// images
	var images []string
	productDoc.Find(".carousel-indicators a img").Each(func(i int, s *goquery.Selection) {
		if src := strings.TrimSpace(s.AttrOr("src", "")); src != "" {
			images = append(images, fmt.Sprintf("https://www.honeysplace.com%s", src))
		}
	})

	// weight
	var strweight string
	productDoc.Find(".section-header").Each(func(i int, header *goquery.Selection) {
		if strings.Contains(strings.TrimSpace(header.Text()), "Product Attributes") {

			header.Parent().Find(".attribute-row").Each(func(j int, row *goquery.Selection) {
				leftText := strings.TrimSpace(row.Find(".left span").Text())
				if leftText == "Weight" {
					strweight = strings.TrimSpace(row.Find(".right").Text())
					return
				}
			})
		}
	})

	weight, err := extractWeight(strweight)
	if err != nil {
		weight = 0
	}
	// stock
	var stock int
	stockStr := nextValue(productDoc.Find(`.label:contains("Stock:")`))
	if strings.Contains(strings.ToLower(stockStr), "out") {
		stock = 0
	} else {
		stock, err = parseStock(stockStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse stock: %w", err)
		}
	}

	// manufacturer => vendor
	manufacturer := nextValue(productDoc.Find(`.label:contains("Manufacturer:")`))
	// upc
	upc := nextValue(productDoc.Find(`.label:contains("UPC:")`))
	// sku
	sku := nextValue(productDoc.Find(`.label:contains("SKU:")`))
	// prices(price, msrp, map)
	price, err := parsePrices(nextValue(productDoc.Find(`.label:contains("Your Price:")`)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse price: %w", err)
	}
	msrp, err := parsePrices(nextValue(productDoc.Find(`.label:contains("MSRP:")`)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse MSRP: %w", err)
	}
	mapPrice, err := parsePrices(nextValue(productDoc.Find(`.label:contains("MAP Price:")`)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse MAP Price: %w", err)
	}

	return &ProductInfo{
		Title:        title,
		Description:  description,
		Images:       images,
		Weight:       weight,
		Manufacturer: manufacturer,
		UPC:          upc,
		Price:        price,
		Msrp:         msrp,
		Map:          mapPrice,
		Stock:        stock,
		SKU:          sku,
	}, nil
}
