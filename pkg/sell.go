package pkg

import (
	"strconv"

	"github.com/gocolly/colly/v2"
)

const TAG_SELL = "td.tasacambio-compra"

func Sell(curr string) float64 {
	var costo float64
	c := colly.NewCollector(
		colly.AllowedDomains("banreservas.com"),
	)

	c.OnHTML(TAG_SELL+curr, func(e *colly.HTMLElement) {
		costo, _ = strconv.ParseFloat(e.Text, 64)
	})
	c.Visit("https://banreservas.com/calculadoras")

	return costo
}
