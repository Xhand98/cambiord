/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Xhand98/cambiord/pkg"

	"github.com/spf13/cobra"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

func newSellCommand() *cobra.Command {
	var currency string
	var round bool
	var currencyMap = map[string]string{
		"USD": "US",
		"EUR": "EU",
	}
	sellCmd := &cobra.Command{

		Use:   "sell <amount>",
		Short: "Returns how much DOP you can get selling currency.",
		Long:  ``,
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			currency = strings.ToUpper(currency)
			if currency != "USD" && currency != "EUR" {
				return fmt.Errorf("Unsuported currency: %s", currency)
			}
			amount, err := strconv.ParseFloat(args[0], 64)
			if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
				return fmt.Errorf("Amount must be a positive number")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			p := message.NewPrinter(language.LatinAmericanSpanish)

			costo := pkg.Sell(currencyMap[currency])
			cantidad, err := strconv.ParseFloat(args[0], 64)
			if err != nil {
				return fmt.Errorf("Error while getting number: %s", err)
			}
			if round {
				p.Printf("RD$%v\n", number.Decimal(math.Floor(cantidad*costo)))
			} else {
				p.Printf("RD$%v\n", number.Decimal(cantidad*costo))
			}
			return nil
		},
	}
	sellCmd.Flags().StringVarP(&currency, "currency", "c", "USD", "Currency that'll be bought.")
	sellCmd.Flags().BoolVarP(&round, "round", "r", false, "Whether the value will be rounded down or not.")
	return sellCmd
}
