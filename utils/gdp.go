package utils

import "math/rand"

func CalculateEstimatedGDP(population int, exchangeRate *float64) *float64 {
	if exchangeRate == nil || *exchangeRate <= 0 || population <= 0 {
		return nil
	}

	randomMultiplier := float64(rand.Intn(1001) + 1000)

	estimatedGDP := (float64(population) * randomMultiplier) / *exchangeRate

	return &estimatedGDP
}
