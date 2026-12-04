package service

import (
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

func formatPaymentAmountExact(amount float64, currency string) string {
	digits := int32(payment.CurrencyMaxFractionDigits(currency))
	return decimal.NewFromFloat(amount).Round(digits).StringFixed(digits)
}

func snapshotPayAmountExact(orderPayAmount float64, currency string, snapshot *paymentOrderProviderSnapshot) string {
	if snapshot != nil {
		if exact := strings.TrimSpace(snapshot.PayAmount); exact != "" {
			return exact
		}
	}
	return formatPaymentAmountExact(orderPayAmount, currency)
}

// paymentAmountsMatch compares provider-paid and expected amounts in minor units.
// Overpay and underpay both fail. Float values are only used when an exact
// decimal string is missing, and are immediately converted to currency precision.
func paymentAmountsMatch(paidExact string, paid float64, expectedExact string, expected float64, currency string) error {
	paidStr := strings.TrimSpace(paidExact)
	if paidStr == "" {
		if !isValidProviderAmount(paid) {
			return fmt.Errorf("invalid paid amount from provider: %v", paid)
		}
		paidStr = formatPaymentAmountExact(paid, currency)
	}
	expectedStr := strings.TrimSpace(expectedExact)
	if expectedStr == "" {
		if !isValidProviderAmount(expected) {
			return fmt.Errorf("invalid expected payment amount: %v", expected)
		}
		expectedStr = formatPaymentAmountExact(expected, currency)
	}

	paidMinor, err := payment.AmountToMinorUnit(paidStr, currency)
	if err != nil {
		return fmt.Errorf("invalid paid amount %s: %w", paidStr, err)
	}
	expectedMinor, err := payment.AmountToMinorUnit(expectedStr, currency)
	if err != nil {
		return fmt.Errorf("invalid expected amount %s: %w", expectedStr, err)
	}
	if paidMinor != expectedMinor {
		return fmt.Errorf("amount mismatch: expected %s, got %s", expectedStr, paidStr)
	}
	return nil
}

// infiniRoundingToleranceMinor returns the allowed minor-unit drift for Infini
// stablecoin-to-USD settlement rounding:
//   - 0.2% of expectedMinor (expectedMinor / 500),
//   - floor of 2 minor units ($0.02) so normal orders tolerate ±1-2 cent drift,
//   - cap of 50 minor units ($0.50) on large orders,
//   - never exceeding 10% of expectedMinor on tiny sub-$0.20 amounts.
func infiniRoundingToleranceMinor(expectedMinor int64) int64 {
	if expectedMinor <= 0 {
		return 0
	}
	tol := expectedMinor / 500
	if tol < 2 {
		tol = 2
	}
	if tol > 50 {
		tol = 50
	}
	if maxTiny := expectedMinor / 10; tol > maxTiny {
		tol = maxTiny
	}
	return tol
}

// infiniPaymentAmountsMatch compares Infini's confirmed USD settlement amount
// against the order snapshot amount while tolerating minor stablecoin FX and
// token-decimal rounding drift. Genuine underpayments and large overpayments
// still fail.
func infiniPaymentAmountsMatch(paidExact string, paid float64, expectedExact string, expected float64, currency string) error {
	paidStr := strings.TrimSpace(paidExact)
	if paidStr == "" {
		if !isValidProviderAmount(paid) {
			return fmt.Errorf("invalid paid amount from provider: %v", paid)
		}
		paidStr = formatPaymentAmountExact(paid, currency)
	}
	expectedStr := strings.TrimSpace(expectedExact)
	if expectedStr == "" {
		if !isValidProviderAmount(expected) {
			return fmt.Errorf("invalid expected payment amount: %v", expected)
		}
		expectedStr = formatPaymentAmountExact(expected, currency)
	}

	paidDec, err := decimal.NewFromString(paidStr)
	if err != nil {
		return fmt.Errorf("invalid paid amount %s: %w", paidStr, err)
	}
	if !paidDec.IsPositive() {
		return fmt.Errorf("invalid paid amount %s: must be positive", paidStr)
	}
	normalizedCurrency, err := payment.CanonicalAmountCurrency(currency)
	if err != nil {
		return fmt.Errorf("invalid currency %s: %w", currency, err)
	}
	digits := int32(payment.CurrencyMaxFractionDigits(normalizedCurrency))
	roundedPaidStr := paidDec.Round(digits).StringFixed(digits)

	paidMinor, err := payment.AmountToMinorUnit(roundedPaidStr, normalizedCurrency)
	if err != nil {
		return fmt.Errorf("invalid paid amount %s: %w", paidStr, err)
	}
	expectedMinor, err := payment.AmountToMinorUnit(expectedStr, normalizedCurrency)
	if err != nil {
		return fmt.Errorf("invalid expected amount %s: %w", expectedStr, err)
	}
	if expectedMinor <= 0 {
		return fmt.Errorf("invalid expected amount %s: must be positive", expectedStr)
	}

	diff := paidMinor - expectedMinor
	if diff < 0 {
		diff = -diff
	}
	if diff > infiniRoundingToleranceMinor(expectedMinor) {
		return fmt.Errorf("amount mismatch: expected %s, got %s", expectedStr, paidStr)
	}
	return nil
}
