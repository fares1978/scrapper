package main

import (
	"bytes"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-resty/resty/v2"
)

func main() {
	loginURL := "https://www.honeysplace.com/login"
	client := resty.New()
	loginPage, _ := client.R().Get(loginURL)
	doc, _ := goquery.NewDocumentFromReader(bytes.NewReader(loginPage.Body()))
	csrf, _ := doc.Find("input[name=_token]").Attr("value")
	_, err := client.R().
		SetFormData(map[string]string{
			"email":    "test@gmail.com",
			"password": "test123",
			"_token":   csrf,
		}).
		Post(loginURL)
	if err != nil {
		log.Fatal(err)
	}
	searchURL := "https://honeysplace.com/product/31677/test-premium-silicone-test-example-10ml-bottles-md-tet"
	productUrl, err := url.Parse(searchURL)
	if !strings.HasPrefix(productUrl.Host, "www.") {
		productUrl.Host = "www." + productUrl.Host
	}
	productPage, err := client.R().Get(productUrl.String())
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(string(productPage.Body()), "Welcome!") {
		productDoc, _ := goquery.NewDocumentFromReader(bytes.NewReader(productPage.Body()))
		wholesalePrice := nextValue(productDoc.Find(`.label:contains("Wholesale:")`))
		price := nextValue(productDoc.Find(`.label:contains("Your Price:")`))
		msrp := nextValue(productDoc.Find(`.label:contains("MSRP:")`))
		mapPrice := nextValue(productDoc.Find(`.label:contains("MAP Price:")`))
		fmt.Println("Wholesale Price:", wholesalePrice)
		fmt.Println("Your Price:", price)   // → "$186.00"
		fmt.Println("MSRP:", msrp)          // → "$499.00"
		fmt.Println("MAP Price:", mapPrice) // → "$399"

		return
	}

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
