package card

import (
	"math/rand"
	"fmt"
	"strings"
	"time"
	"unicode"
)


func sanitizeCarNumber(cardNumber string) string {
	var builder strings.Builder

	for _, char := range cardNumber {
		if unicode.IsDigit(char){
			builder.WriteRune(char)
		}
	}

	return builder.String()
}

func maskCardNumber(cardNumber string) string {
	clean := sanitizeCarNumber(cardNumber)

	if len(clean) <= 4 {
		return "****"
	}

	last4 := clean[len(clean)-4:]
	return "**** **** **** " + last4
}

func extractBIN(cardNumber string) string {
	clean := sanitizeCarNumber(cardNumber)

	if len(clean) < 6 {
		return ""
	}

	return clean[:6]
}

func luhnValid(cardNumber string) bool {
	clean := sanitizeCarNumber(cardNumber)

	if len(clean) < 12 {
		return false
	}

	sum := 0
	shouldDouble := false

	for i := len(clean) - 1; i >= 0; i-- {
		digit := int(clean[i] - '0')

		if shouldDouble{
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		shouldDouble = !shouldDouble
	}

	return sum%10 == 0
}

func validateExpiry(month int, year int) bool {
	if month < 1 || month > 12 {
		return false
	}

	now := time.Now()
	currentYear := now.Year()
	currentMonth := int(now.Month())

	if year < currentYear {
		return false
	}

	if year == currentYear && month < currentMonth {
		return false
	}

	return true
}

func validateCVV(cvv string, brand string) bool {
	for _, char := range cvv {
		if !unicode.IsDigit(char) {
			return false
		}
	}

	if brand == "American Express" {
		return len(cvv) == 4
	}

	return len(cvv) == 3
}

func calculateRiskScore(req ValidateCardRequest, profile *BINProfile, luhnOK bool, expiryOK bool, cvvOK bool) (int, string, []string) {
	score := 0
	reasons := []string{}

	if !luhnOK {
		score += 50
		reasons = append(reasons, "Card number failed Luhn validation")
	}

	if !expiryOK {
		score += 35
		reasons = append(reasons, "Card is expired or expiry date is invalid")
	}

	if !cvvOK {
		score += 25
		reasons = append(reasons, "CVV is invalid")
	}

	if profile == nil {
		score += 30
		reasons = append(reasons, "BIN prefix was not found in demo dataset")
	} else {
		if strings.ToUpper(req.CountryISOCode) != strings.ToUpper(profile.Country.ISOCode) {
			score += 20
			reasons = append(reasons, "Input country does not match issuing country")
		}

		if profile.RiskLevel == "medium" {
			score += 10
			reasons = append(reasons, "Issuing BIN has medium demo risk level")
		}
	}

	if req.Amount <= 0 {
		score += 20
		reasons = append(reasons, "Amount must be greater than zero")
	}

	if req.Amount > 5000 {
		score += 25
		reasons = append(reasons, "Large transaction amount")
	}

	if score > 100 {
		score = 100
	}

	level := "low"
	if score >= 70 {
		level = "high"
	} else if score >= 35 {
		level = "medium"
	}

	return score, level, reasons
}

func fakeTransaction(approved bool, processingMS int64) FakeTransaction {
	status := "declined"
	if approved {
		status = "approved"
	}

	return FakeTransaction{
		ID:           fmt.Sprintf("TX_%d%d", time.Now().UnixNano(), rand.Intn(9999)),
		Status:       status,
		Processor:    "cardCheck-demo-gateway",
		ProcessingMS: processingMS,
	}
}
