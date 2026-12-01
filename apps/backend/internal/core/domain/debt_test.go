package domain

import (
	"reflect"
	"slices"
	"testing"
)

func TestSimplifyDebts(t *testing.T) {
	tests := []struct {
		name     string
		balances map[UserID]int64
		expected []Transaction
	}{
		{
			name:     "Everyone is settled",
			balances: map[UserID]int64{"Alice": 0, "Bob": 0},
			expected: nil,
		},
		{
			name: "One debtor, one creditor",
			balances: map[UserID]int64{
				"Alice": 1500,
				"Bob":   -1500,
			},
			expected: []Transaction{
				{From: "Bob", To: "Alice", Amount: 1500},
			},
		},
		{
			name: "The Middleman Chain (A owes B, B owes C)",
			balances: map[UserID]int64{
				"Alice":   -1000,
				"Bob":     0,
				"Charlie": 1000,
			},
			expected: []Transaction{
				{From: "Alice", To: "Charlie", Amount: 1000},
			},
		},
		{
			name: "Multiple debtors to one creditor",
			balances: map[UserID]int64{
				"Alice":   2000,
				"Bob":     -1500,
				"Charlie": -500,
			},
			expected: []Transaction{
				{From: "Bob", To: "Alice", Amount: 1500},
				{From: "Charlie", To: "Alice", Amount: 500},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SimplifyDebts(tt.balances)

			if len(got) == 0 && len(tt.expected) == 0 {
				return
			}

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("SimplifyDebts() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSimplifyDebts_TiesAreOrderedByUserID(t *testing.T) {
	balances := map[UserID]int64{"dave": -500, "carol": -500, "bob": 500, "alice": 500}
	want := []Transaction{
		{From: "carol", To: "alice", Amount: 500},
		{From: "dave", To: "bob", Amount: 500},
	}
	for range 50 {
		if got := SimplifyDebts(balances); !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
