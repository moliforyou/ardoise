package domain

import (
	"cmp"
	"slices"
)

// Transaction is a debt settlement instruction: From owes To the given Amount in cents.
type Transaction struct {
	From   UserID
	To     UserID
	Amount int64
}

// SimplifyDebts settles a net-balance map by greedily matching the largest debtor with the largest creditor. Ties go to the lower user ID. The result is short but not always minimal.
func SimplifyDebts(balances map[UserID]int64) []Transaction {
	type person struct {
		id      UserID
		balance int64
	}

	var debtors []person
	var creditors []person

	for id, bal := range balances {
		if bal < 0 {
			debtors = append(debtors, person{id, -bal})
		} else if bal > 0 {
			creditors = append(creditors, person{id, bal})
		}
	}

	byBalanceThenID := func(a, b person) int {
		if c := cmp.Compare(b.balance, a.balance); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	}
	slices.SortFunc(debtors, byBalanceThenID)
	slices.SortFunc(creditors, byBalanceThenID)

	var transactions []Transaction
	i, j := 0, 0

	for i < len(debtors) && j < len(creditors) {
		debtor := &debtors[i]
		creditor := &creditors[j]

		settleAmount := min(creditor.balance, debtor.balance)

		transactions = append(transactions, Transaction{
			From:   debtor.id,
			To:     creditor.id,
			Amount: settleAmount,
		})

		debtor.balance -= settleAmount
		creditor.balance -= settleAmount

		if debtor.balance == 0 {
			i++
		}
		if creditor.balance == 0 {
			j++
		}
	}

	return transactions
}
