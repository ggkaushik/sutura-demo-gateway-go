package main

import "testing"

func TestProtectCardFingerprintLength(t *testing.T) {
	_, sum := protectCard("4111111111111111")
	if len(sum) != 16 {
		t.Fatalf("want 16 bytes, got %d", len(sum))
	}
}
