package models

import (
	"fmt"
	"math"
)

func AmountToCents(amount float64) (int64, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, fmt.Errorf("amount must be a valid number")
	}
	if amount <= 0 {
		return 0, fmt.Errorf("amount must be greater than 0")
	}
	cents := int64(math.Round(amount * 100))
	if cents <= 0 {
		return 0, fmt.Errorf("amount must be greater than 0")
	}
	return cents, nil
}

func CentsToAmount(cents int64) float64 {
	return float64(cents) / 100
}
