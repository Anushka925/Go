package main

import "fmt"

func FormatRupees(paise int64) string {
	rupees := paise / 100
	left := paise % 100
	return fmt.Sprintf("₹%d.%02d", rupees, left)
}