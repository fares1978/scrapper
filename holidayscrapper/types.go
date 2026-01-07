package holidayscrapper

import "encoding/xml"

type Product struct {
	HolydayID       string  `xml:"ProductID" json:"HolydayID"`
	Title           string  `xml:"ItemDescription" json:"Title"`
	Qty             int     `xml:"Qty" json:"Qty"`
	Price           float64 `xml:"ListPrice" json:"Price"`
	UPC             string  `xml:"UPC" json:"UPC"`
	VendorProductID string  `xml:"VendorProductID" json:"VendorProductID"`
	Manufacturer    string  `xml:"Manufacturer" json:"Manufacturer"`
	ImageSmall      string  `xml:"ImageSmall" json:"ImageSmall"`
	Description     string  `xml:"LongDescription" json:"Description"`
	Category        string  `xml:"Category" json:"Category"`
	Weight          float64 `xml:"ItemWeight" json:"Weight"`
}

type Result struct {
	XMLName  xml.Name  `xml:"Result"`
	Status   string    `xml:"Status"`
	Products []Product `xml:"Product"`
}

type ProductImage struct {
	Src string `json:"src"`
}
