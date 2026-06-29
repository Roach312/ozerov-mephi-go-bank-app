package security

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// GenerateCardNumber returns a 16-digit card number that passes the Luhn check.
func GenerateCardNumber() (string, error) {
	digits := make([]int, 16)
	digits[0] = 4 // Visa-like leading digit
	for i := 1; i < 15; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits[i] = int(n.Int64())
	}
	digits[15] = luhnCheckDigit(digits[:15])

	var sb strings.Builder
	for _, d := range digits {
		sb.WriteByte(byte('0' + d))
	}
	return sb.String(), nil
}

// luhnCheckDigit computes the Luhn check digit for the given payload digits.
func luhnCheckDigit(digits []int) int {
	sum := 0
	double := true
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return (10 - (sum % 10)) % 10
}

// ValidLuhn reports whether a numeric string satisfies the Luhn checksum.
func ValidLuhn(number string) bool {
	if number == "" {
		return false
	}
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		c := number[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

// GenerateCVV returns a random 3-digit CVV string.
func GenerateCVV() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%03d", n.Int64()), nil
}

// GenerateExpiry returns an expiry date string (MM/YY) yearsAhead in the future.
func GenerateExpiry(yearsAhead int) string {
	t := time.Now().AddDate(yearsAhead, 0, 0)
	return fmt.Sprintf("%02d/%02d", int(t.Month()), t.Year()%100)
}
