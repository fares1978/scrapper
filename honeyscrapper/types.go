package honeyscrapper

type ProductInfo struct {
	Title        string
	Description  string
	Manufacturer string
	SKU          string
	UPC          string
	Map          float64
	Msrp         float64
	Price        float64
	Stock        int
	Weight       float64
	Images       []string
}
