package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()
	// Test someone born exactly 20 years ago today
	dob1 := now.AddDate(-20, 0, 0)
	if age := CalculateAge(dob1); age != 20 {
		t.Errorf("Expected 20, got %d", age)
	}

	// Test someone born 20 years and 1 day in the future (hasn't had birthday yet this year)
	dob2 := now.AddDate(-20, 0, 1)
	if age := CalculateAge(dob2); age != 19 {
		t.Errorf("Expected 19, got %d", age)
	}
}
