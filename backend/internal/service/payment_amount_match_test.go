//go:build unit

package service

import "testing"

func TestPaymentAmountsMatchUsesMinorUnits(t *testing.T) {
	t.Parallel()

	if err := paymentAmountsMatch("7.50", 0, "7.5", 0, "USD"); err != nil {
		t.Fatalf("equivalent USD strings should match: %v", err)
	}
	if err := paymentAmountsMatch("7.50", 0, "7.49", 0, "USD"); err == nil {
		t.Fatal("expected underpay to fail")
	}
	if err := paymentAmountsMatch("7.51", 0, "7.50", 0, "USD"); err == nil {
		t.Fatal("expected overpay to fail")
	}
	if err := paymentAmountsMatch("50.00", 0, "50", 0, "CNY"); err != nil {
		t.Fatalf("equivalent CNY strings should match: %v", err)
	}
	if err := paymentAmountsMatch("7.50", 0, "7.50", 0, "USDT"); err != nil {
		t.Fatalf("USDT should use 2 decimal minor units: %v", err)
	}
	if err := paymentAmountsMatch("", 0, "7.50", 0, "USD"); err == nil {
		t.Fatal("expected missing paid amount to fail")
	}
}

func TestInfiniPaymentAmountsMatchAllowsBoundedRoundingDrift(t *testing.T) {
	t.Parallel()

	acceptCases := []struct {
		name     string
		paid     string
		expected string
	}{
		{name: "exact match", paid: "7.50", expected: "7.50"},
		{name: "small order 1 cent under", paid: "7.49", expected: "7.50"},
		{name: "small order 1 cent over", paid: "7.51", expected: "7.50"},
		{name: "mid order 1 cent under", paid: "299.84", expected: "299.85"},
		{name: "large order 1 cent over", paid: "749.64", expected: "749.63"},
		{name: "large order sub-cent string rounds within tolerance", paid: "749.6398", expected: "749.63"},
		{name: "large order rounded up to whole dollar within cap", paid: "750.00", expected: "749.63"},
		{name: "tiny order 1 cent drift", paid: "0.11", expected: "0.10"},
	}
	for _, tc := range acceptCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := infiniPaymentAmountsMatch(tc.paid, 0, tc.expected, 0, "USD"); err != nil {
				t.Fatalf("expected %s vs %s to match within Infini tolerance, got: %v", tc.paid, tc.expected, err)
			}
		})
	}

	rejectCases := []struct {
		name     string
		paid     string
		expected string
	}{
		{name: "small order 3 cents under exceeds floor", paid: "7.47", expected: "7.50"},
		{name: "small order partial payment", paid: "3.00", expected: "7.50"},
		{name: "small order 50 cents over", paid: "8.00", expected: "7.50"},
		{name: "large order underpay beyond cap", paid: "749.00", expected: "749.63"},
		{name: "large order overpay beyond cap", paid: "750.20", expected: "749.63"},
		{name: "tiny sub-10-cent order drift rejected", paid: "0.04", expected: "0.05"},
		{name: "missing paid amount", paid: "", expected: "7.50"},
		{name: "non-positive paid amount", paid: "0.00", expected: "7.50"},
	}
	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := infiniPaymentAmountsMatch(tc.paid, 0, tc.expected, 0, "USD"); err == nil {
				t.Fatalf("expected %s vs %s to be rejected", tc.paid, tc.expected)
			}
		})
	}
}
