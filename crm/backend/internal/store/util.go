package store

import "strconv"

// itoa is a tiny helper for building positional SQL placeholders.
func itoa(i int) string { return strconv.Itoa(i) }

// TokensToUSD converts platform tokens to USD. Most platforms price a token at
// roughly $0.05; this ratio is centralized so it can be tuned later.
const tokenUSDRate = 0.05

// TokensToUSD returns the USD value of a token count.
func TokensToUSD(tokens int) float64 { return float64(tokens) * tokenUSDRate }
