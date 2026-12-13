package pkg

import (
	"fmt"
	"strconv"

	"github.com/gocolly/colly/v2"
)

var ()

const TAG = "td.tasacambio-venta"

func Buy(curr string) float64 {
	var costo float64
	c := colly.NewCollector(
		colly.AllowedDomains("banreservas.com"),
	)

	c.OnHTML(TAG+curr, func(e *colly.HTMLElement) {
		costo, _ = strconv.ParseFloat(e.Text, 64)
	})
	c.Visit("https://banreservas.com/calculadoras")
	fmt.Printf("El precio es %f", costo)
	return costo
}
