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

func newBuyCommand() *cobra.Command {
	var currency string
	var round bool
	var amount float64
	var err error
	var currencyMap = map[string]string{
		"USD": "US",
		"EUR": "EU",
	}
	buyCmd := &cobra.Command{
		Use:   "buy <amount>",
		Short: "Returns how much DOPs do you need to buy n currency.",
		Long:  ``,
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			currency = strings.ToUpper(currency)
			if currency != "USD" && currency != "EUR" {
				return fmt.Errorf("Unsupported currency: %s", currency)
			}
			amount, err = strconv.ParseFloat(args[0], 64)
			if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
				return fmt.Errorf("Amount must be a positive number")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			p := message.NewPrinter(language.LatinAmericanSpanish)

			cost := pkg.Buy(currencyMap[currency])
			if round {
				p.Printf("RD$%v\n", number.Decimal(math.Floor(amount*cost)))
			} else {
				p.Printf("RD$%v\n", number.Decimal(amount*cost))
			}
			return nil
		},
	}
	buyCmd.Flags().StringVarP(&currency, "currency", "c", "USD", "Currency that'll be bought.")
	buyCmd.Flags().BoolVarP(&round, "round", "r", false, "Whether the value will be rounded down or not.")
	return buyCmd
}
