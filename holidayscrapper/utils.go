package holidayscrapper

import (
	"fmt"
	"io"
	"regexp"

	"github.com/PuerkitoBio/goquery"
)

func extractPID(text string) string {
	re := regexp.MustCompile(`PID=(\d+)`)
	matches := re.FindStringSubmatch(text)
	if len(matches) != 2 {
		return ""
	}
	return matches[1]
}

func parseHolidayProductImages(b io.ReadCloser) ([]ProductImage, error) {

	qryDoc, err := goquery.NewDocumentFromReader(b)
	if err != nil {
		return nil, err
	}
	var images []ProductImage
	_ = qryDoc.Find(".selectors a").Each(func(i int, s *goquery.Selection) {
		imgSrc, _ := s.Attr("href")
		prImg := ProductImage{Src: fmt.Sprintf("https://www.holidayproducts.com/%s", imgSrc)}
		images = append(images, prImg)
	})
	// just main image
	if len(images) == 0 {
		s := qryDoc.Find(".MagicZoom").First()
		imgSrc, _ := s.Attr("href")
		prImg := ProductImage{Src: fmt.Sprintf("https://www.holidayproducts.com/%s", imgSrc)}
		images = append(images, prImg)
	}

	return images, nil
}
